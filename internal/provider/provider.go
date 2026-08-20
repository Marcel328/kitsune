package provider

import (
	"context"
	"github.com/nyc/kitsune/internal/model"
)

type Provider interface {
	Name() string

	Chat(
		ctx context.Context,
		req model.ChatRequest,
	) (*model.ChatResponse, error)

	ChatStream(
		ctx context.Context,
		req model.ChatRequest,
	) (<-chan model.StreamChunk, error)
}
