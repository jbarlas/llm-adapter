package ollama

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/jbarlas/llm-go"
	"github.com/ollama/ollama/api"
)

// Config contains configuration for the Ollama provider
type Config struct {
	BaseURL string        // Ollama server URL (default: http://localhost:11434)
	Model   string        // Model to use (e.g., "llama3.2")
	Timeout time.Duration // Request timeout (default: 30s)
}

// Provider implements the llm.Provider interface for Ollama
type Provider struct {
	client *api.Client
	model  string
}

// New creates a new Ollama provider
func New(cfg Config) (*Provider, error) {
	if cfg.Model == "" {
		return nil, &llm.ErrInvalidConfig{
			Field:   "Model",
			Message: "model name is required",
		}
	}

	// Set defaults
	if cfg.BaseURL == "" {
		cfg.BaseURL = "http://localhost:11434"
	}
	if cfg.Timeout == 0 {
		cfg.Timeout = 30 * time.Second
	}

	// Parse and validate URL
	baseURL, err := url.Parse(cfg.BaseURL)
	if err != nil {
		return nil, &llm.ErrInvalidConfig{
			Field:   "BaseURL",
			Message: fmt.Sprintf("invalid URL: %v", err),
		}
	}

	// Create Ollama client
	client := api.NewClient(baseURL, http.DefaultClient)

	return &Provider{
		client: client,
		model:  cfg.Model,
	}, nil
}

// Generate implements llm.Provider.Generate
func (p *Provider) Generate(ctx context.Context, req llm.GenerateRequest) (*llm.Response, error) {
	var result strings.Builder

	// Build Ollama request
	ollamaReq := &api.GenerateRequest{
		Model:  p.model,
		Prompt: req.Prompt,
		System: req.SystemPrompt,
		Options: map[string]interface{}{
			"temperature": req.Temperature,
		},
	}

	// Add max tokens if specified
	if req.MaxTokens > 0 {
		ollamaReq.Options["num_predict"] = req.MaxTokens
	}

	// Add stop words if specified
	if len(req.StopWords) > 0 {
		ollamaReq.Options["stop"] = req.StopWords
	}

	// Call Ollama API
	err := p.client.Generate(ctx, ollamaReq, func(resp api.GenerateResponse) error {
		result.WriteString(resp.Response)
		return nil
	})

	if err != nil {
		return nil, &llm.ErrGenerationFailed{
			Provider: "ollama",
			Err:      err,
		}
	}

	return &llm.Response{
		Text:         result.String(),
		FinishReason: "stop",
		Metadata: map[string]interface{}{
			"model": p.model,
		},
	}, nil
}

// Chat implements llm.Provider.Chat
func (p *Provider) Chat(ctx context.Context, messages []llm.Message, opts ...llm.ChatOption) (*llm.Response, error) {
	// Apply options
	options := llm.ApplyChatOptions(opts...)

	// Convert to Ollama message format
	ollamaMessages := make([]api.Message, len(messages))
	for i, msg := range messages {
		ollamaMessages[i] = api.Message{
			Role:    msg.Role,
			Content: msg.Content,
		}
	}

	// Build request
	ollamaReq := &api.ChatRequest{
		Model:    p.model,
		Messages: ollamaMessages,
		Options: map[string]interface{}{
			"temperature": options.Temperature,
		},
	}

	// Add max tokens if specified
	if options.MaxTokens > 0 {
		ollamaReq.Options["num_predict"] = options.MaxTokens
	}

	var result strings.Builder

	// Call Ollama API
	err := p.client.Chat(ctx, ollamaReq, func(resp api.ChatResponse) error {
		result.WriteString(resp.Message.Content)
		return nil
	})

	if err != nil {
		return nil, &llm.ErrGenerationFailed{
			Provider: "ollama",
			Err:      err,
		}
	}

	return &llm.Response{
		Text:         result.String(),
		FinishReason: "stop",
		Metadata: map[string]interface{}{
			"model": p.model,
		},
	}, nil
}

// Stream implements llm.Provider.Stream
func (p *Provider) Stream(ctx context.Context, req llm.GenerateRequest, callback llm.StreamCallback) error {
	// Build Ollama request
	ollamaReq := &api.GenerateRequest{
		Model:  p.model,
		Prompt: req.Prompt,
		System: req.SystemPrompt,
		Options: map[string]interface{}{
			"temperature": req.Temperature,
		},
	}

	// Add max tokens if specified
	if req.MaxTokens > 0 {
		ollamaReq.Options["num_predict"] = req.MaxTokens
	}

	// Add stop words if specified
	if len(req.StopWords) > 0 {
		ollamaReq.Options["stop"] = req.StopWords
	}

	// Call Ollama API with streaming callback
	err := p.client.Generate(ctx, ollamaReq, func(resp api.GenerateResponse) error {
		return callback(resp.Response)
	})

	if err != nil {
		return &llm.ErrGenerationFailed{
			Provider: "ollama",
			Err:      err,
		}
	}

	return nil
}
