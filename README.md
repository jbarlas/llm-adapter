# LLM-Go: Universal Go Package for LLM Interactions

A clean, reusable Go package for interacting with various LLM providers through a unified interface. Use locally with Ollama or swap to cloud providers (OpenAI, Anthropic, etc.) with a simple config change.

## Why This Package?

- **Provider Agnostic**: Write once, run with any LLM provider
- **Local-First**: Prototype for free with Ollama on your Mac
- **Production Ready**: Easy switch to cloud APIs when needed
- **Dual Purpose**: Use as a Go library or standalone CLI tool
- **Clean Architecture**: Interface-based, testable, mockable

## Quick Start

### As a Library
```go
package main

import (
    "context"
    "fmt"
    "time"
    "github.com/jbarlas/llm-go"
    "github.com/jbarlas/llm-go/providers/ollama"
    "github.com/jbarlas/llm-go/providers/anthropic"
)

func main() {
    // Option 1: Initialize with Ollama (local)
    ollamaProvider, err := ollama.New(ollama.Config{
        BaseURL: "http://localhost:11434",
        Model:   "llama3.2",
        Timeout: 30 * time.Second,
    })
    if err != nil {
        panic(err)
    }
    client := llm.NewClient(ollamaProvider)

    // Option 2: Initialize with Anthropic (cloud)
    anthropicProvider, err := anthropic.New(anthropic.Config{
        APIKey:  os.Getenv("ANTHROPIC_API_KEY"),
        Model:   "claude-3-5-sonnet-20241022",
        Timeout: 30 * time.Second,
    })
    if err != nil {
        panic(err)
    }
    client = llm.NewClient(anthropicProvider)

    // Generate a response
    resp, err := client.Generate(context.Background(), llm.GenerateRequest{
        Prompt:      "Explain Go interfaces in simple terms",
        Temperature: 0.7,
        MaxTokens:   500,
    })
    if err != nil {
        panic(err)
    }

    fmt.Println(resp.Text)
}
```

### As a CLI Tool
```bash
# Install
go install github.com/jbarlas/llm-go/cmd/llm@latest

# Use with Ollama (local)
llm "Explain recursion"

# Specify model
llm "Write a haiku about coding" --model llama3.2

# Use streaming output
llm "Tell me a story" --stream

# Switch to Anthropic
export ANTHROPIC_API_KEY=your-api-key
llm "Explain quantum computing" --provider anthropic --model claude-3-5-sonnet-20241022

# Use with system prompt
llm "What is 2+2?" --provider anthropic --model claude-3-5-sonnet-20241022 --system "You are a helpful math tutor"
```

## Features

- ✅ Multiple provider support (Ollama, Anthropic)
- ✅ Streaming and non-streaming responses
- ✅ Multi-turn chat conversations
- ✅ Configuration via env vars or code
- ✅ Context-aware operations (cancellation, timeouts)
- ✅ Comprehensive error handling
- 🚧 Middleware support (retry, caching, rate limiting, logging) - Coming soon
- 🚧 OpenAI and AWS Bedrock providers - Coming soon
- 🚧 100% test coverage with mocks - In progress

## Installation
```bash
# As a library
go get github.com/yourusername/llm-go

# CLI tool
go install github.com/yourusername/llm-go/cmd/llm@latest
```

## Project Structure
```
llm-go/
├── README.md                 # This file
├── PROJECT.md               # Development roadmap
├── go.mod
├── go.sum
│
├── provider.go              # Core Provider interface
├── client.go                # Main client with factory pattern
├── config.go                # Configuration types and loaders
├── types.go                 # Request/Response types
├── errors.go                # Custom error types
│
├── providers/               # Provider implementations
│   ├── ollama/
│   │   ├── ollama.go       # Ollama provider
│   │   └── ollama_test.go
│   ├── openai/
│   │   ├── openai.go       # OpenAI provider
│   │   └── openai_test.go
│   ├── anthropic/
│   │   ├── anthropic.go    # Anthropic provider
│   │   └── anthropic_test.go
│   └── mock/
│       └── mock.go         # Mock provider for testing
│
├── middleware/              # Composable middleware
│   ├── retry.go            # Automatic retry logic
│   ├── cache.go            # Response caching
│   ├── ratelimit.go        # Rate limiting
│   └── logging.go          # Request/response logging
│
├── cmd/
│   └── llm/                # CLI application
│       ├── main.go
│       ├── generate.go     # Generate command
│       ├── chat.go         # Interactive chat command
│       └── config.go       # CLI config management
│
├── examples/               # Usage examples
│   ├── simple/
│   │   └── main.go        # Basic usage
│   ├── streaming/
│   │   └── main.go        # Streaming responses
│   ├── chat/
│   │   └── main.go        # Multi-turn conversation
│   └── middleware/
│       └── main.go        # Using middleware
│
└── internal/              # Internal utilities
    ├── testutil/         # Test helpers
    └── version/          # Version information
```

## Core Interfaces
```go
// Provider is the main interface all LLM providers implement
type Provider interface {
    // Generate a single response from a prompt
    Generate(ctx context.Context, req GenerateRequest) (*Response, error)
    
    // Chat with multi-turn conversation support
    Chat(ctx context.Context, messages []Message, opts ...ChatOption) (*Response, error)
    
    // Stream generates a response with streaming callback
    Stream(ctx context.Context, req GenerateRequest, callback StreamCallback) error
}

// GenerateRequest contains all parameters for a generation request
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
    FinishReason string                 // Why generation stopped
    Metadata     map[string]interface{} // Provider-specific metadata
}

// StreamCallback is called for each chunk in streaming mode
type StreamCallback func(chunk string) error
```

## Configuration

### Getting API Keys

#### Anthropic (Claude)
1. Sign up at [console.anthropic.com](https://console.anthropic.com/)
2. Navigate to API Keys section
3. Create a new API key (starts with `sk-ant-api03-...`)
4. Set the environment variable:
   ```bash
   export ANTHROPIC_API_KEY="sk-ant-api03-your-key-here"
   ```

#### Ollama (Local)
- No API key needed! Just install Ollama and run:
  ```bash
  ollama serve
  ollama pull llama3.2
  ```

### Environment Variables
```bash
# Ollama-specific
export OLLAMA_URL=http://localhost:11434  # Optional, defaults to localhost

# Anthropic-specific (REQUIRED for Anthropic provider)
export ANTHROPIC_API_KEY=sk-ant-api03-...

# OpenAI-specific (Coming soon)
export OPENAI_API_KEY=sk-...
export OPENAI_BASE_URL=https://api.openai.com/v1  # Optional
```

### Config File (llm-config.yaml)
```yaml
provider: ollama
model: llama3.2

ollama:
  url: http://localhost:11434
  
openai:
  api_key: ${OPENAI_API_KEY}
  base_url: https://api.openai.com/v1
  
anthropic:
  api_key: ${ANTHROPIC_API_KEY}

defaults:
  temperature: 0.7
  max_tokens: 1000
  timeout: 30s
  max_retries: 3
```

### Programmatic Configuration
```go
client, err := llm.New(llm.Config{
    Provider:   "ollama",
    Model:      "llama3.2",
    OllamaURL:  "http://localhost:11434",
    Timeout:    30 * time.Second,
    MaxRetries: 3,
})
```

## Usage Examples

### Basic Generation
```go
client, _ := llm.New(llm.Config{Provider: "ollama", Model: "llama3.2"})

resp, err := client.Generate(ctx, llm.GenerateRequest{
    Prompt:      "Explain the benefits of Go",
    Temperature: 0.7,
    MaxTokens:   500,
})

fmt.Println(resp.Text)
```

### Streaming Output
```go
err := client.Stream(ctx, llm.GenerateRequest{
    Prompt: "Tell me a story",
}, func(chunk string) error {
    fmt.Print(chunk)
    return nil
})
```

### Multi-Turn Chat
```go
messages := []llm.Message{
    {Role: "system", Content: "You are a helpful coding assistant"},
    {Role: "user", Content: "How do I reverse a string in Go?"},
}

resp, err := client.Chat(ctx, messages)
fmt.Println(resp.Text)

// Continue conversation
messages = append(messages, 
    llm.Message{Role: "assistant", Content: resp.Text},
    llm.Message{Role: "user", Content: "Can you show me with error handling?"},
)

resp, err = client.Chat(ctx, messages)
```

### With Middleware
```go
import (
    "github.com/yourusername/llm-go"
    "github.com/yourusername/llm-go/middleware"
)

// Add retry and logging
client, _ := llm.New(llm.Config{
    Provider: "ollama",
    Model:    "llama3.2",
})

// Wrap with middleware
client = middleware.WithRetry(client, 3, time.Second)
client = middleware.WithLogging(client, log.Default())
client = middleware.WithCache(client, 1*time.Hour)

// Now all requests automatically retry, log, and cache
resp, err := client.Generate(ctx, llm.GenerateRequest{
    Prompt: "Explain caching",
})
```

### Switching Providers
```go
// Development: Use Ollama (free, local)
devClient, _ := llm.New(llm.Config{
    Provider: "ollama",
    Model:    "llama3.2",
})

// Production: Use OpenAI
prodClient, _ := llm.New(llm.Config{
    Provider: "openai",
    Model:    "gpt-4",
    APIKey:   os.Getenv("OPENAI_API_KEY"),
})

// Same interface, different backend
analyzeText := func(client llm.Provider, text string) error {
    resp, err := client.Generate(ctx, llm.GenerateRequest{
        Prompt: fmt.Sprintf("Analyze: %s", text),
    })
    // Process response...
    return err
}

analyzeText(devClient, "sample text")  // Uses Ollama
analyzeText(prodClient, "sample text") // Uses OpenAI
```

### Custom Provider Implementation
```go
// Implement the Provider interface for your custom backend
type CustomProvider struct {
    endpoint string
}

func (p *CustomProvider) Generate(ctx context.Context, req llm.GenerateRequest) (*llm.Response, error) {
    // Your custom implementation
    return &llm.Response{Text: "..."}, nil
}

func (p *CustomProvider) Chat(ctx context.Context, messages []llm.Message, opts ...llm.ChatOption) (*llm.Response, error) {
    // Your custom implementation
    return &llm.Response{Text: "..."}, nil
}

func (p *CustomProvider) Stream(ctx context.Context, req llm.GenerateRequest, callback llm.StreamCallback) error {
    // Your custom implementation
    return nil
}

// Use it with the standard client
client := llm.Client{Provider: &CustomProvider{endpoint: "https://my-llm.com"}}
```

## Development Roadmap

See [PROJECT.md](PROJECT.md) for detailed development phases and implementation notes.

### Phase 1: Core Foundation ✅
- [x] Define core interfaces
- [x] Implement Ollama provider
- [x] Basic client with factory pattern
- [x] Simple CLI tool

### Phase 2: Additional Providers
- [x] Anthropic provider implementation
- [ ] OpenAI provider implementation
- [ ] AWS Bedrock provider

### Phase 3: Advanced Features
- [ ] Retry middleware
- [ ] Caching middleware
- [ ] Rate limiting middleware
- [ ] Request/response logging
- [ ] Streaming chat support

### Phase 4: Developer Experience
- [ ] Comprehensive examples
- [ ] Integration tests
- [ ] Documentation site
- [ ] Performance benchmarks

## Testing
```bash
# Run all tests
go test ./...

# Run with coverage
go test -cover ./...

# Run specific provider tests
go test ./providers/ollama/...

# Integration tests (requires Ollama running)
go test -tags=integration ./...

# Benchmark tests
go test -bench=. ./...
```

### Mock Provider for Testing
```go
import "github.com/yourusername/llm-go/providers/mock"

func TestMyFunction(t *testing.T) {
    mockProvider := mock.NewProvider()
    mockProvider.SetResponse("Expected response")
    
    client := llm.Client{Provider: mockProvider}
    
    // Test your code
    result, err := myFunction(client)
    // Assert...
}
```

## Hardware Requirements

### For Ollama (Local)
- **Minimum**: Apple Silicon Mac (M1/M2/M3/M4) or Linux/Windows with compatible CPU
- **Recommended**: 16GB+ RAM for 7B models, 32GB+ for 13B models, 48GB+ for 30B models
- **Optimal**: M4 Pro/Max with 48GB+ RAM (can run 70B models with quantization)

### For Cloud Providers
- Any system with internet connection
- API keys from respective providers

## FAQ

**Q: Why not just use the provider SDKs directly?**  
A: Provider lock-in. This package lets you switch providers with a config change, not a code rewrite.

**Q: Does this add latency compared to direct provider APIs?**  
A: Negligible (~1ms overhead). The interface layer is thin and just forwards requests.

**Q: Can I use multiple providers in the same app?**  
A: Yes! Create multiple clients with different configs.

**Q: How do I handle provider-specific features?**  
A: Use the `Metadata` field in responses or type-assert to provider-specific types.

**Q: Is Ollama really fast enough for production?**  
A: For many use cases, yes. On an M4 Pro, 7B models are very fast. For scale, use cloud APIs.

**Q: Can I fine-tune models?**  
A: Currently focused on inference. Fine-tuning support planned for future release.

## Contributing

Contributions welcome! Please:

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Write tests for your changes
4. Ensure all tests pass (`go test ./...`)
5. Submit a pull request

## License

MIT License - see [LICENSE](LICENSE) file for details.

## Acknowledgments

- [Ollama](https://ollama.ai/) for excellent local LLM runtime
- [OpenAI](https://openai.com/) for the API standard
- [Anthropic](https://anthropic.com/) for Claude
- Go community for excellent tooling

## Support

- 📖 [Documentation](https://github.com/yourusername/llm-go/wiki)
- 🐛 [Issue Tracker](https://github.com/yourusername/llm-go/issues)
- 💬 [Discussions](https://github.com/yourusername/llm-go/discussions)

---

**Current Status**: 🚧 In Active Development  
**Version**: v0.1.0 (Alpha)  
**Go Version**: 1.21+

Built with ❤️ for developers who want LLM flexibility without vendor lock-in.