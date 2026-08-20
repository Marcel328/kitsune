// Package router resolves Kitsune model aliases to concrete providers and
// provider-specific model names.
package router

import (
	"errors"
	"fmt"

	"github.com/nyc/kitsune/internal/provider"
)

var (
	// ErrModelNotFound indicates that a model alias is not configured.
	ErrModelNotFound = errors.New("model not found")

	// ErrProviderNotFound indicates that a configured provider is not
	// registered in the router.
	ErrProviderNotFound = errors.New("provider not found")
)

// ModelConfig maps a user-facing model alias to a provider and its real model
// name.
type ModelConfig struct {
	Provider string
	Model    string
}

// Route is the result of resolving a model alias.
type Route struct {
	Provider provider.Provider
	Model    string
}

// Router resolves model aliases into executable routes.
type Router interface {
	Resolve(model string) (*Route, error)
}

// StaticRouter resolves aliases from in-memory configuration.
type StaticRouter struct {
	models    map[string]ModelConfig
	providers map[string]provider.Provider
}

// New creates a Router from model configurations and registered providers.
// The input maps are copied so later caller mutations do not change the
// router.
func New(
	models map[string]ModelConfig,
	providers map[string]provider.Provider,
) Router {
	modelConfigs := make(map[string]ModelConfig, len(models))
	for name, config := range models {
		modelConfigs[name] = config
	}

	registeredProviders := make(map[string]provider.Provider, len(providers))
	for name, p := range providers {
		registeredProviders[name] = p
	}

	return &StaticRouter{
		models:    modelConfigs,
		providers: registeredProviders,
	}
}

// Resolve converts a Kitsune model alias into a provider and concrete model
// name.
func (r *StaticRouter) Resolve(model string) (*Route, error) {
	config, ok := r.models[model]
	if !ok {
		return nil, fmt.Errorf("%w: %q", ErrModelNotFound, model)
	}

	p, ok := r.providers[config.Provider]
	if !ok {
		return nil, fmt.Errorf("%w: %q", ErrProviderNotFound, config.Provider)
	}

	return &Route{
		Provider: p,
		Model:    config.Model,
	}, nil
}
