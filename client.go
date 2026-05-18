package llm

import (
	"context"
)

// Client wraps a Provider and provides a convenient interface
type Client struct {
	Provider Provider
}

// NewClient creates a new LLM client with the given provider
func NewClient(provider Provider) *Client {
	return &Client{Provider: provider}
}

// Generate creates a single response from a prompt
func (c *Client) Generate(ctx context.Context, req GenerateRequest) (*Response, error) {
	return c.Provider.Generate(ctx, req)
}

// Chat handles multi-turn conversation
func (c *Client) Chat(ctx context.Context, messages []Message, opts ...ChatOption) (*Response, error) {
	return c.Provider.Chat(ctx, messages, opts...)
}

// Stream generates a response with streaming callback
func (c *Client) Stream(ctx context.Context, req GenerateRequest, callback StreamCallback) error {
	return c.Provider.Stream(ctx, req, callback)
}
