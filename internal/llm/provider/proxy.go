package provider

import (
	"fmt"
	"strings"

	"github.com/JePhyllisCyber/AutoAgent/internal/config"
	"github.com/JePhyllisCyber/AutoAgent/internal/llm/models"
)

// NewProxyProvider creates a Provider that routes all requests through an
// OpenRouter-style proxy gateway (OpenAI-compatible API with custom base URL).
// It uses modelMap to translate local model IDs to the proxy's model IDs.
func NewProxyProvider(opts ...ProviderClientOption) (Provider, error) {
	cfg := config.Get()
	if cfg == nil || cfg.Proxy == nil || !cfg.Proxy.Enabled {
		return nil, fmt.Errorf("proxy not configured")
	}

	proxyCfg := cfg.Proxy

	// Build OpenAI client options with proxy base URL and headers
	openaiOpts := []OpenAIOption{
		WithOpenAIBaseURL(proxyCfg.BaseURL),
	}

	if len(proxyCfg.Headers) > 0 {
		openaiOpts = append(openaiOpts, WithOpenAIExtraHeaders(proxyCfg.Headers))
	}

	// Apply proxy API key if the caller didn't provide one
	clientOptions := providerClientOptions{}
	for _, o := range opts {
		o(&clientOptions)
	}
	if clientOptions.apiKey == "" && proxyCfg.APIKey != "" {
		opts = append(opts, WithAPIKey(proxyCfg.APIKey))
	}
	opts = append(opts, WithOpenAIOptions(openaiOpts...))

	// Resolve the model ID through modelMap
	if clientOptions.model.ID != "" {
		if mapped, ok := proxyCfg.ModelMap[string(clientOptions.model.ID)]; ok {
			// Create a copy with the mapped API model name
			mappedModel := clientOptions.model
			mappedModel.APIModel = mapped
			// Replace the model option
			newOpts := []ProviderClientOption{}
			for _, o := range opts {
				// Skip the original model option
				isModelOpt := false
				testOpts := providerClientOptions{}
				o(&testOpts)
				if testOpts.model.ID == clientOptions.model.ID {
					isModelOpt = true
				}
				if !isModelOpt {
					newOpts = append(newOpts, o)
				}
			}
			newOpts = append(newOpts, WithModel(mappedModel))
			opts = newOpts
		} else {
			// Try stripping provider prefix (e.g., "anthropic.claude-4-sonnet" → "claude-4-sonnet")
			parts := strings.SplitN(string(clientOptions.model.ID), ".", 2)
			if len(parts) == 2 {
				mappedModel := clientOptions.model
				mappedModel.APIModel = parts[1]
				newOpts := []ProviderClientOption{}
				for _, o := range opts {
					testOpts := providerClientOptions{}
					o(&testOpts)
					if testOpts.model.ID != clientOptions.model.ID {
						newOpts = append(newOpts, o)
					}
				}
				newOpts = append(newOpts, WithModel(mappedModel))
				opts = newOpts
			}
		}
	}

	return NewProvider(models.ProviderOpenAI, opts...)
}
