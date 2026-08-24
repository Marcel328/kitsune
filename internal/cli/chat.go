package cli

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/nyc/kitsune/internal/gateway"
	"github.com/nyc/kitsune/internal/model"
	"github.com/nyc/kitsune/internal/provider"
	"github.com/nyc/kitsune/internal/provider/deepseek"
	"github.com/nyc/kitsune/internal/router"
)

func runChat(args []string) error {
	flags := flag.NewFlagSet("chat", flag.ContinueOnError)
	flags.SetOutput(os.Stderr)

	modelName := flags.String("model", "deepseek-chat", "model name")
	flags.StringVar(modelName, "m", "deepseek-chat", "model name")
	stream := flags.Bool("stream", false, "enable streaming output")
	flags.BoolVar(stream, "s", false, "enable streaming output")
	timeout := flags.Duration("timeout", 60*time.Second, "request timeout")

	if err := flags.Parse(args); err != nil {
		return err
	}

	stdin, err := readStdin()
	if err != nil {
		return fmt.Errorf("read stdin: %w", err)
	}

	prompt := strings.TrimSpace(strings.Join(flags.Args(), " "))
	if prompt == "" && stdin == "" {
		return fmt.Errorf("chat requires a prompt or stdin input")
	}

	content := prompt
	if stdin != "" {
		if content != "" {
			content += "\n\n"
		}
		content += stdin
	}

	apiKey := strings.TrimSpace(os.Getenv("DEEPSEEK_API_KEY"))
	if apiKey == "" {
		return fmt.Errorf("DEEPSEEK_API_KEY is not set")
	}

	deepseekProvider := deepseek.New(deepseek.Config{
		BaseURL: os.Getenv("DEEPSEEK_BASE_URL"),
		APIKey:  apiKey,
	})

	providers := map[string]provider.Provider{
		"deepseek": deepseekProvider,
	}
	models := map[string]router.ModelConfig{
		*modelName: {
			Provider: "deepseek",
			Model:    *modelName,
		},
	}

	g := gateway.New(router.New(models, providers))

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	ctx, cancel := context.WithTimeout(ctx, *timeout)
	defer cancel()

	req := model.ChatRequest{
		Model: *modelName,
		Messages: []model.Message{
			{
				Role:    model.RoleUser,
				Content: content,
			},
		},
	}

	if *stream {
		return runStreamingChat(ctx, g, req)
	}

	response, err := g.Chat(ctx, req)
	if err != nil {
		return err
	}

	fmt.Println(response.Content)
	return nil
}

func runStreamingChat(
	ctx context.Context,
	g *gateway.Gateway,
	req model.ChatRequest,
) error {
	chunks, err := g.ChatStream(ctx, req)
	if err != nil {
		return err
	}

	for chunk := range chunks {
		if chunk.Content != "" {
			fmt.Print(chunk.Content)
		}
		if chunk.Done {
			break
		}
	}
	fmt.Println()
	return nil
}

func readStdin() (string, error) {
	info, err := os.Stdin.Stat()
	if err != nil {
		return "", err
	}
	if info.Mode()&os.ModeCharDevice != 0 {
		return "", nil
	}

	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(data)), nil
}
