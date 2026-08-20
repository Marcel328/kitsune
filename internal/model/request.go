package model

// ChatRequest is the provider-independent input to a chat completion.
//
// Model is a Kitsune model alias before routing and the provider's concrete
// model name after routing. Temperature and MaxTokens are optional; their
// zero values mean that the provider may use its default.
type ChatRequest struct {
	Model string `json:"model"`
	Messages []Message `json:"messages"`
	Temperature float64 `json:"temperature,omitempty"`
	MaxTokens   int     `json:"max_tokens,omitempty"`
}
