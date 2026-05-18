package llm

import "context"

// Provider is the main interface all LLM providers must implement
type Provider interface {
	// Generate creates a single response from a prompt
	Generate(ctx context.Context, req GenerateRequest) (*Response, error)

	// Chat handles multi-turn conversation
	Chat(ctx context.Context, messages []Message, opts ...ChatOption) (*Response, error)

	// Stream generates a response with streaming callback
	Stream(ctx context.Context, req GenerateRequest, callback StreamCallback) error
}
