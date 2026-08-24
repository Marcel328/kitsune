// Package deepseek implements DeepSeek's OpenAI-compatible chat API.
package deepseek

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/nyc/kitsune/internal/model"
)

const defaultBaseURL = "https://api.deepseek.com"

// Config configures the DeepSeek provider.
type Config struct {
	BaseURL    string
	APIKey     string
	HTTPClient *http.Client
}

// Provider implements provider.Provider for DeepSeek.
type Provider struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

// New creates a DeepSeek Provider. BaseURL may be either an API root such as
// "https://api.deepseek.com" or a versioned root ending in "/v1".
func New(cfg Config) *Provider {
	baseURL := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if baseURL == "" {
		baseURL = defaultBaseURL
	}

	return &Provider{
		baseURL:    baseURL,
		apiKey:     cfg.APIKey,
		httpClient: cfg.HTTPClient,
	}
}

// Name returns the provider registry name used by the model router.
func (p *Provider) Name() string {
	return "deepseek"
}

// Chat sends a non-streaming chat completion request.
func (p *Provider) Chat(
	ctx context.Context,
	req model.ChatRequest,
) (*model.ChatResponse, error) {
	body, err := json.Marshal(chatRequest{
		Model:       req.Model,
		Messages:    req.Messages,
		Temperature: req.Temperature,
		MaxTokens:   req.MaxTokens,
	})
	if err != nil {
		return nil, fmt.Errorf("marshal DeepSeek request: %w", err)
	}

	response, err := p.do(ctx, body, false)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()

	if err := checkResponse(response); err != nil {
		return nil, err
	}

	var completion chatResponse
	if err := json.NewDecoder(response.Body).Decode(&completion); err != nil {
		return nil, fmt.Errorf("decode DeepSeek response: %w", err)
	}
	if len(completion.Choices) == 0 {
		return nil, fmt.Errorf("DeepSeek response contains no choices")
	}

	return &model.ChatResponse{
		Model:   completion.Model,
		Content: completion.Choices[0].Message.Content,
		Usage: model.Usage{
			InputTokens:  completion.Usage.PromptTokens,
			OutputTokens: completion.Usage.CompletionTokens,
			TotalTokens:  completion.Usage.TotalTokens,
		},
	}, nil
}

// ChatStream sends a streaming chat completion request. The returned channel
// is closed when the upstream stream ends or the context is cancelled.
func (p *Provider) ChatStream(
	ctx context.Context,
	req model.ChatRequest,
) (<-chan model.StreamChunk, error) {
	body, err := json.Marshal(chatRequest{
		Model:       req.Model,
		Messages:    req.Messages,
		Temperature: req.Temperature,
		MaxTokens:   req.MaxTokens,
		Stream:      true,
	})
	if err != nil {
		return nil, fmt.Errorf("marshal DeepSeek stream request: %w", err)
	}

	response, err := p.do(ctx, body, true)
	if err != nil {
		return nil, err
	}
	if err := checkResponse(response); err != nil {
		response.Body.Close()
		return nil, err
	}

	chunks := make(chan model.StreamChunk)
	go func() {
		defer close(chunks)
		defer response.Body.Close()

		scanner := bufio.NewScanner(response.Body)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line == "" || !strings.HasPrefix(line, "data:") {
				continue
			}

			data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
			if data == "[DONE]" {
				if !sendChunk(ctx, chunks, model.StreamChunk{Done: true}) {
					return
				}
				return
			}

			var completion streamResponse
			if err := json.Unmarshal([]byte(data), &completion); err != nil {
				// The current StreamChunk API has no asynchronous error field.
				// Close the stream; the stream model can carry this later.
				return
			}
			if len(completion.Choices) == 0 {
				continue
			}

			if !sendChunk(ctx, chunks, model.StreamChunk{
				Content: completion.Choices[0].Delta.Content,
			}) {
				return
			}
		}
	}()

	return chunks, nil
}

type chatRequest struct {
	Model       string          `json:"model"`
	Messages    []model.Message `json:"messages"`
	Temperature float64         `json:"temperature,omitempty"`
	MaxTokens   int             `json:"max_tokens,omitempty"`
	Stream      bool            `json:"stream,omitempty"`
}

type chatResponse struct {
	Model   string `json:"model"`
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Usage usage `json:"usage"`
}

type streamResponse struct {
	Choices []struct {
		Delta struct {
			Content string `json:"content"`
		} `json:"delta"`
	} `json:"choices"`
}

type usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

func (p *Provider) do(
	ctx context.Context,
	body []byte,
	stream bool,
) (*http.Response, error) {
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		p.endpoint(),
		bytes.NewReader(body),
	)
	if err != nil {
		return nil, fmt.Errorf("create DeepSeek request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	if p.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+p.apiKey)
	}
	if stream {
		req.Header.Set("Accept", "text/event-stream")
	}

	client := p.httpClient
	if client == nil {
		client = http.DefaultClient
	}

	response, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("call DeepSeek API: %w", err)
	}
	return response, nil
}

func (p *Provider) endpoint() string {
	if strings.HasSuffix(p.baseURL, "/v1") {
		return p.baseURL + "/chat/completions"
	}
	return p.baseURL + "/chat/completions"
}

func checkResponse(response *http.Response) error {
	if response.StatusCode >= http.StatusOK && response.StatusCode < http.StatusMultipleChoices {
		return nil
	}

	message, _ := io.ReadAll(io.LimitReader(response.Body, 64*1024))
	return fmt.Errorf("DeepSeek API returned %s: %s", response.Status, strings.TrimSpace(string(message)))
}

func sendChunk(
	ctx context.Context,
	chunks chan<- model.StreamChunk,
	chunk model.StreamChunk,
) bool {
	select {
	case chunks <- chunk:
		return true
	case <-ctx.Done():
		return false
	}
}
