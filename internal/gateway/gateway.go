// Package gateway contains Kitsune's provider-independent application core.
package gateway

import (
	"context"

	"github.com/nyc/kitsune/internal/model"
	"github.com/nyc/kitsune/internal/router"
)

// Gateway is the shared entry point used by CLI and serverless adapters.
// It knows how to route a request, but not how any individual provider talks
// to its upstream API.
type Gateway struct {
	router router.Router
}

// New creates a Gateway using the supplied model router.
func New(r router.Router) *Gateway {
	return &Gateway{router: r}
}

// Chat executes a non-streaming chat request.
func (g *Gateway) Chat(
	ctx context.Context,
	req model.ChatRequest,
) (*model.ChatResponse, error) {
	route, err := g.router.Resolve(req.Model)
	if err != nil {
		return nil, err
	}

	// Router resolves the user-facing alias to the concrete provider model.
	req.Model = route.Model

	return route.Provider.Chat(ctx, req)
}

// ChatStream executes a streaming chat request.
func (g *Gateway) ChatStream(
	ctx context.Context,
	req model.ChatRequest,
) (<-chan model.StreamChunk, error) {
	route, err := g.router.Resolve(req.Model)
	if err != nil {
		return nil, err
	}

	req.Model = route.Model

	return route.Provider.ChatStream(ctx, req)
}
