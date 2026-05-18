package anthropic

import (
	"context"
	"fmt"
	"time"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
	"github.com/jbarlas/llm-go"
)

// Config contains configuration for the Anthropic provider
type Config struct {
	APIKey  string        // Anthropic API key (required)
	Model   string        // Model to use (e.g., "claude-3-5-sonnet-20241022")
	Timeout time.Duration // Request timeout (default: 30s)
}

// Provider implements the llm.Provider interface for Anthropic
type Provider struct {
	client anthropic.Client
	model  anthropic.Model
}

// New creates a new Anthropic provider
func New(cfg Config) (*Provider, error) {
	if cfg.APIKey == "" {
		return nil, &llm.ErrInvalidConfig{
			Field:   "APIKey",
			Message: "API key is required",
		}
	}

	if cfg.Model == "" {
		return nil, &llm.ErrInvalidConfig{
			Field:   "Model",
			Message: "model name is required",
		}
	}

	// Set default timeout
	if cfg.Timeout == 0 {
		cfg.Timeout = 30 * time.Second
	}

	// Create Anthropic client
	client := anthropic.NewClient(
		option.WithAPIKey(cfg.APIKey),
		option.WithRequestTimeout(cfg.Timeout),
	)

	return &Provider{
		client: client,
		model:  anthropic.Model(cfg.Model),
	}, nil
}

// Generate implements llm.Provider.Generate
func (p *Provider) Generate(ctx context.Context, req llm.GenerateRequest) (*llm.Response, error) {
	// Build request parameters
	maxTokens := int64(req.MaxTokens)
	if maxTokens == 0 {
		maxTokens = 1024
	}

	params := anthropic.MessageNewParams{
		Model:     p.model,
		MaxTokens: maxTokens,
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(anthropic.NewTextBlock(req.Prompt)),
		},
	}

	// Add temperature if specified
	if req.Temperature > 0 {
		params.Temperature = anthropic.Float(req.Temperature)
	}

	// Add system prompt if specified
	if req.SystemPrompt != "" {
		params.System = []anthropic.TextBlockParam{
			{Text: req.SystemPrompt},
		}
	}

	// Add stop sequences if specified
	if len(req.StopWords) > 0 {
		params.StopSequences = req.StopWords
	}

	// Call Anthropic API
	message, err := p.client.Messages.New(ctx, params)
	if err != nil {
		return nil, &llm.ErrGenerationFailed{
			Provider: "anthropic",
			Err:      err,
		}
	}

	// Extract text from content blocks
	var text string
	for _, block := range message.Content {
		if textBlock, ok := block.AsAny().(anthropic.TextBlock); ok {
			text += textBlock.Text
		}
	}

	return &llm.Response{
		Text:         text,
		TokensUsed:   int(message.Usage.InputTokens + message.Usage.OutputTokens),
		FinishReason: string(message.StopReason),
		Metadata: map[string]interface{}{
			"model":         message.Model,
			"input_tokens":  message.Usage.InputTokens,
			"output_tokens": message.Usage.OutputTokens,
		},
	}, nil
}

// Chat implements llm.Provider.Chat
func (p *Provider) Chat(ctx context.Context, messages []llm.Message, opts ...llm.ChatOption) (*llm.Response, error) {
	// Apply options
	options := llm.ApplyChatOptions(opts...)

	// Convert to Anthropic message format
	anthropicMessages := make([]anthropic.MessageParam, 0, len(messages))
	var systemPrompt string

	for _, msg := range messages {
		switch msg.Role {
		case "system":
			// Anthropic handles system messages separately
			systemPrompt = msg.Content
		case "user":
			anthropicMessages = append(anthropicMessages, anthropic.NewUserMessage(
				anthropic.NewTextBlock(msg.Content),
			))
		case "assistant":
			anthropicMessages = append(anthropicMessages, anthropic.NewAssistantMessage(
				anthropic.NewTextBlock(msg.Content),
			))
		}
	}

	// Build request parameters
	maxTokens := int64(options.MaxTokens)
	if maxTokens == 0 {
		maxTokens = 1024
	}

	params := anthropic.MessageNewParams{
		Model:     p.model,
		Messages:  anthropicMessages,
		MaxTokens: maxTokens,
	}

	// Add temperature
	if options.Temperature > 0 {
		params.Temperature = anthropic.Float(options.Temperature)
	}

	// Add system prompt (from options or extracted from messages)
	if options.SystemPrompt != "" {
		params.System = []anthropic.TextBlockParam{
			{Text: options.SystemPrompt},
		}
	} else if systemPrompt != "" {
		params.System = []anthropic.TextBlockParam{
			{Text: systemPrompt},
		}
	}

	// Call Anthropic API
	message, err := p.client.Messages.New(ctx, params)
	if err != nil {
		return nil, &llm.ErrGenerationFailed{
			Provider: "anthropic",
			Err:      err,
		}
	}

	// Extract text from content blocks
	var text string
	for _, block := range message.Content {
		if textBlock, ok := block.AsAny().(anthropic.TextBlock); ok {
			text += textBlock.Text
		}
	}

	return &llm.Response{
		Text:         text,
		TokensUsed:   int(message.Usage.InputTokens + message.Usage.OutputTokens),
		FinishReason: string(message.StopReason),
		Metadata: map[string]interface{}{
			"model":         message.Model,
			"input_tokens":  message.Usage.InputTokens,
			"output_tokens": message.Usage.OutputTokens,
		},
	}, nil
}

// Stream implements llm.Provider.Stream
func (p *Provider) Stream(ctx context.Context, req llm.GenerateRequest, callback llm.StreamCallback) error {
	// Build request parameters
	maxTokens := int64(req.MaxTokens)
	if maxTokens == 0 {
		maxTokens = 1024
	}

	params := anthropic.MessageNewParams{
		Model:     p.model,
		MaxTokens: maxTokens,
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(anthropic.NewTextBlock(req.Prompt)),
		},
	}

	// Add temperature if specified
	if req.Temperature > 0 {
		params.Temperature = anthropic.Float(req.Temperature)
	}

	// Add system prompt if specified
	if req.SystemPrompt != "" {
		params.System = []anthropic.TextBlockParam{
			{Text: req.SystemPrompt},
		}
	}

	// Add stop sequences if specified
	if len(req.StopWords) > 0 {
		params.StopSequences = req.StopWords
	}

	// Create streaming request
	stream := p.client.Messages.NewStreaming(ctx, params)

	// Process stream
	for stream.Next() {
		event := stream.Current()

		// Handle content block delta events which contain text chunks
		if deltaEvent, ok := event.AsAny().(anthropic.ContentBlockDeltaEvent); ok {
			if textDelta, ok := deltaEvent.Delta.AsAny().(anthropic.TextDelta); ok {
				if err := callback(textDelta.Text); err != nil {
					return err
				}
			}
		}
	}

	if err := stream.Err(); err != nil {
		return &llm.ErrGenerationFailed{
			Provider: "anthropic",
			Err:      fmt.Errorf("streaming failed: %w", err),
		}
	}

	return nil
}
