package llm

// GenerateRequest contains all parameters for a text generation request
type GenerateRequest struct {
	Prompt       string   // The input prompt
	MaxTokens    int      // Maximum tokens to generate
	Temperature  float64  // Sampling temperature (0.0-2.0)
	SystemPrompt string   // System/instruction prompt
	StopWords    []string // Stop sequences
}

// Message represents a single message in a conversation
type Message struct {
	Role    string // "system", "user", or "assistant"
	Content string // Message content
}

// Response contains the LLM's response and metadata
type Response struct {
	Text         string                 // Generated text
	TokensUsed   int                    // Total tokens consumed
	FinishReason string                 // Why generation stopped ("stop", "length", "error")
	Metadata     map[string]interface{} // Provider-specific metadata
}

// StreamCallback is called for each chunk in streaming mode
type StreamCallback func(chunk string) error

// ChatOption configures chat requests
type ChatOption func(*chatOptions)

type chatOptions struct {
	Temperature  float64
	MaxTokens    int
	SystemPrompt string
}

// WithTemperature sets the sampling temperature for chat
func WithTemperature(temp float64) ChatOption {
	return func(opts *chatOptions) {
		opts.Temperature = temp
	}
}

// WithMaxTokens sets the maximum tokens for chat
func WithMaxTokens(tokens int) ChatOption {
	return func(opts *chatOptions) {
		opts.MaxTokens = tokens
	}
}

// WithSystemPrompt sets the system prompt for chat
func WithSystemPrompt(prompt string) ChatOption {
	return func(opts *chatOptions) {
		opts.SystemPrompt = prompt
	}
}

// ApplyChatOptions applies options to create chatOptions
func ApplyChatOptions(opts ...ChatOption) chatOptions {
	options := chatOptions{
		Temperature: 0.7,
		MaxTokens:   1000,
	}
	for _, opt := range opts {
		opt(&options)
	}
	return options
}
