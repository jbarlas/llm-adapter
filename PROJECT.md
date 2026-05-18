# LLM-Go: Project Implementation Guide

This document contains implementation details, architecture decisions, and development phases for the LLM-Go package.

## Development Environment

**Target Platform**: macOS (Apple Silicon M4 Pro, 48GB RAM)  
**Primary Use Case**: Local development with Ollama, production flexibility with cloud APIs  
**Go Version**: 1.21+

## Architecture Decisions

### 1. Interface-Based Design

**Decision**: Use Go interfaces as the primary abstraction  
**Rationale**:
- Easy to mock for testing
- Providers can be swapped at runtime
- Compile-time type safety
- Follows Go best practices
```go
type Provider interface {
    Generate(ctx context.Context, req GenerateRequest) (*Response, error)
    Chat(ctx context.Context, messages []Message, opts ...ChatOption) (*Response, error)
    Stream(ctx context.Context, req GenerateRequest, callback StreamCallback) error
}
```

### 2. Factory Pattern for Client Creation

**Decision**: Use factory pattern with configuration structs  
**Rationale**:
- Single point of configuration
- Easy to extend with new providers
- Clear error handling at initialization
- Supports env vars, config files, and programmatic config
```go
client, err := llm.New(llm.Config{
    Provider: "ollama",
    Model:    "llama3.2",
})
```

### 3. Context-First Design

**Decision**: All operations require `context.Context`  
**Rationale**:
- Enables cancellation and timeouts
- Standard Go practice for I/O operations
- Supports distributed tracing (future)

### 4. Middleware as Decorators

**Decision**: Middleware wraps Provider interface  
**Rationale**:
- Composable (stack multiple middleware)
- Each middleware is independently testable
- No core logic changes needed
```go
type RetryMiddleware struct {
    provider Provider
    retries  int
}

func (m *RetryMiddleware) Generate(ctx, req) (*Response, error) {
    // Retry logic wrapping m.provider.Generate
}
```

### 5. Streaming as Callback Pattern

**Decision**: Use callback function for streaming  
**Rationale**:
- Simpler than channels for this use case
- Easier error propagation
- Less goroutine management

## Implementation Phases

### Phase 1: Core Foundation (Week 1)

**Goal**: Get basic package working with Ollama

**Tasks**:
1. ✅ Initialize Go module
```bash
   go mod init github.com/yourusername/llm-go
```

2. ✅ Define core interfaces (`provider.go`, `types.go`)
   - `Provider` interface
   - `GenerateRequest`, `Response`, `Message` types
   - `StreamCallback` type
   - Error types

3. ✅ Implement Ollama provider (`providers/ollama/ollama.go`)
   - Use `github.com/ollama/ollama/api` package
   - Implement `Generate()`, `Chat()`, `Stream()`
   - Handle Ollama-specific quirks

4. ✅ Create client with factory (`client.go`)
   - `New()` function
   - Provider registration
   - Configuration loading

5. ✅ Basic CLI (`cmd/llm/main.go`)
```bash
   llm "your prompt here"
```

**Deliverables**:
- Working package for Ollama
- Simple CLI tool
- Basic tests

### Phase 2: Configuration & Usability (Week 2)

**Goal**: Make configuration flexible and user-friendly

**Tasks**:
1. Configuration loaders (`config.go`)
   - Load from environment variables
   - Load from YAML/JSON file
   - Validation and defaults

2. Enhanced CLI commands
   - `llm generate` - Single generation
   - `llm chat` - Interactive chat
   - `llm models` - List available models
   - Configuration via flags and config file

3. Error handling improvements
   - Custom error types
   - Helpful error messages
   - Error wrapping with context

4. Documentation
   - Godoc comments for all public APIs
   - Usage examples in `examples/`

**Deliverables**:
- Multiple configuration methods
- Enhanced CLI with subcommands
- Comprehensive examples

### Phase 3: Additional Providers (Week 3)

**Goal**: Add OpenAI and Anthropic support

**Tasks**:
1. OpenAI provider (`providers/openai/openai.go`)
   - Use official OpenAI SDK
   - Map our interface to OpenAI API
   - Handle API keys, rate limits

2. Anthropic provider (`providers/anthropic/anthropic.go`)
   - Use Anthropic SDK
   - Handle Claude-specific features
   - Proper error mapping

3. Provider-specific options
   - Allow passing provider-specific parameters
   - Use `Metadata` field for responses

4. Integration tests
   - Test against real APIs (with test keys)
   - Validate responses match interface

**Deliverables**:
- Working OpenAI provider
- Working Anthropic provider
- Provider comparison tests

### Phase 4: Middleware & Advanced Features (Week 4)

**Goal**: Production-ready features

**Tasks**:
1. Retry middleware (`middleware/retry.go`)
   - Exponential backoff
   - Configurable retry count
   - Respect context cancellation

2. Caching middleware (`middleware/cache.go`)
   - In-memory LRU cache
   - TTL support
   - Cache key generation

3. Rate limiting (`middleware/ratelimit.go`)
   - Token bucket algorithm
   - Per-provider limits
   - Respect API rate limits

4. Logging middleware (`middleware/logging.go`)
   - Request/response logging
   - Token usage tracking
   - Performance metrics

5. Streaming chat support
   - Multi-turn streaming conversations
   - Proper state management

**Deliverables**:
- Production-ready middleware
- Performance benchmarks
- Monitoring/observability hooks

### Phase 5: Polish & Release (Week 5)

**Goal**: Package ready for public use

**Tasks**:
1. Comprehensive testing
   - 90%+ code coverage
   - Integration tests for all providers
   - Benchmarks

2. Documentation
   - Complete README
   - API documentation (godoc)
   - Tutorial blog post
   - Video walkthrough

3. CI/CD setup
   - GitHub Actions for tests
   - Automated releases
   - Docker image for CLI

4. Community
   - Contributing guidelines
   - Issue templates
   - Example projects

**Deliverables**:
- v1.0.0 release
- Published documentation
- Community infrastructure

## Technical Implementation Notes

### Ollama Provider Details
```go
// providers/ollama/ollama.go
package ollama

import (
    "context"
    "strings"
    "github.com/ollama/ollama/api"
    "github.com/yourusername/llm-go"
)

type Config struct {
    BaseURL string
    Model   string
    Timeout time.Duration
}

type Provider struct {
    client *api.Client
    model  string
}

func New(cfg Config) (*Provider, error) {
    client, err := api.ClientFromEnvironment()
    if err != nil {
        return nil, fmt.Errorf("ollama client: %w", err)
    }
    
    return &Provider{
        client: client,
        model:  cfg.Model,
    }, nil
}

func (p *Provider) Generate(ctx context.Context, req llm.GenerateRequest) (*llm.Response, error) {
    var result strings.Builder
    
    err := p.client.Generate(ctx, &api.GenerateRequest{
        Model:  p.model,
        Prompt: req.Prompt,
        System: req.SystemPrompt,
        Options: map[string]interface{}{
            "temperature": req.Temperature,
            "num_predict": req.MaxTokens,
            "stop":        req.StopWords,
        },
    }, func(resp api.GenerateResponse) error {
        result.WriteString(resp.Response)
        return nil
    })
    
    if err != nil {
        return nil, fmt.Errorf("ollama generate: %w", err)
    }
    
    return &llm.Response{
        Text: result.String(),
        // Note: Ollama doesn't easily expose token counts
        FinishReason: "stop",
    }, nil
}

func (p *Provider) Stream(ctx context.Context, req llm.GenerateRequest, callback llm.StreamCallback) error {
    return p.client.Generate(ctx, &api.GenerateRequest{
        Model:  p.model,
        Prompt: req.Prompt,
        System: req.SystemPrompt,
        Options: map[string]interface{}{
            "temperature": req.Temperature,
            "num_predict": req.MaxTokens,
        },
    }, func(resp api.GenerateResponse) error {
        return callback(resp.Response)
    })
}

func (p *Provider) Chat(ctx context.Context, messages []llm.Message, opts ...llm.ChatOption) (*llm.Response, error) {
    // Convert to Ollama message format
    ollamaMessages := make([]api.Message, len(messages))
    for i, msg := range messages {
        ollamaMessages[i] = api.Message{
            Role:    msg.Role,
            Content: msg.Content,
        }
    }
    
    var result strings.Builder
    
    err := p.client.Chat(ctx, &api.ChatRequest{
        Model:    p.model,
        Messages: ollamaMessages,
    }, func(resp api.ChatResponse) error {
        result.WriteString(resp.Message.Content)
        return nil
    })
    
    if err != nil {
        return nil, fmt.Errorf("ollama chat: %w", err)
    }
    
    return &llm.Response{
        Text:         result.String(),
        FinishReason: "stop",
    }, nil
}
```

### Configuration Loading
```go
// config.go
package llm

import (
    "os"
    "time"
    "gopkg.in/yaml.v3"
)

type Config struct {
    Provider   string        `yaml:"provider" env:"LLM_PROVIDER"`
    Model      string        `yaml:"model" env:"LLM_MODEL"`
    OllamaURL  string        `yaml:"ollama_url" env:"OLLAMA_URL"`
    APIKey     string        `yaml:"api_key" env:"LLM_API_KEY"`
    Timeout    time.Duration `yaml:"timeout" env:"LLM_TIMEOUT"`
    MaxRetries int           `yaml:"max_retries" env:"LLM_MAX_RETRIES"`
}

// NewFromEnv loads config from environment variables
func NewFromEnv() (Config, error) {
    cfg := Config{
        Provider:   getEnv("LLM_PROVIDER", "ollama"),
        Model:      getEnv("LLM_MODEL", "llama3.2"),
        OllamaURL:  getEnv("OLLAMA_URL", "http://localhost:11434"),
        APIKey:     os.Getenv("LLM_API_KEY"),
        Timeout:    30 * time.Second,
        MaxRetries: 3,
    }
    
    return cfg, cfg.Validate()
}

// NewFromFile loads config from YAML file
func NewFromFile(path string) (Config, error) {
    data, err := os.ReadFile(path)
    if err != nil {
        return Config{}, err
    }
    
    var cfg Config
    if err := yaml.Unmarshal(data, &cfg); err != nil {
        return Config{}, err
    }
    
    return cfg, cfg.Validate()
}

func (c Config) Validate() error {
    if c.Provider == "" {
        return errors.New("provider is required")
    }
    if c.Model == "" {
        return errors.New("model is required")
    }
    return nil
}

func getEnv(key, defaultValue string) string {
    if value := os.Getenv(key); value != "" {
        return value
    }
    return defaultValue
}
```

### CLI Implementation
```go
// cmd/llm/main.go
package main

import (
    "context"
    "fmt"
    "os"
    
    "github.com/spf13/cobra"
    "github.com/yourusername/llm-go"
)

var (
    provider    string
    model       string
    temperature float64
    maxTokens   int
    stream      bool
)

var rootCmd = &cobra.Command{
    Use:   "llm [prompt]",
    Short: "LLM CLI tool",
    Args:  cobra.MinimumNArgs(1),
    Run:   generate,
}

func init() {
    rootCmd.Flags().StringVar(&provider, "provider", "ollama", "LLM provider")
    rootCmd.Flags().StringVar(&model, "model", "llama3.2", "Model to use")
    rootCmd.Flags().Float64Var(&temperature, "temperature", 0.7, "Temperature")
    rootCmd.Flags().IntVar(&maxTokens, "max-tokens", 1000, "Max tokens")
    rootCmd.Flags().BoolVar(&stream, "stream", false, "Stream output")
}

func generate(cmd *cobra.Command, args []string) {
    prompt := args[0]
    
    client, err := llm.New(llm.Config{
        Provider: provider,
        Model:    model,
    })
    if err != nil {
        fmt.Fprintf(os.Stderr, "Error: %v\n", err)
        os.Exit(1)
    }
    
    ctx := context.Background()
    
    req := llm.GenerateRequest{
        Prompt:      prompt,
        Temperature: temperature,
        MaxTokens:   maxTokens,
    }
    
    if stream {
        err = client.Stream(ctx, req, func(chunk string) error {
            fmt.Print(chunk)
            return nil
        })
        fmt.Println()
    } else {
        resp, err := client.Generate(ctx, req)
        if err == nil {
            fmt.Println(resp.Text)
        }
    }
    
    if err != nil {
        fmt.Fprintf(os.Stderr, "Error: %v\n", err)
        os.Exit(1)
    }
}

func main() {
    if err := rootCmd.Execute(); err != nil {
        os.Exit(1)
    }
}
```

## Testing Strategy

### Unit Tests
- Mock Provider for testing client logic
- Test each provider implementation independently
- Test configuration loading
- Test error handling

### Integration Tests
- Test against real Ollama instance (local)
- Test against OpenAI/Anthropic with test API keys
- Validate response formats match interface

### Benchmark Tests
```go
func BenchmarkOllamaGenerate(b *testing.B) {
    client, _ := ollama.New(ollama.Config{Model: "llama3.2"})
    ctx := context.Background()
    req := llm.GenerateRequest{Prompt: "Say hello"}
    
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        client.Generate(ctx, req)
    }
}
```

## Performance Targets

**On M4 Pro (48GB RAM) with Ollama:**
- 7B models: < 100ms first token, ~50 tokens/sec
- 13B models: < 200ms first token, ~30 tokens/sec
- 30B models (4-bit): < 500ms first token, ~15 tokens/sec

## Security Considerations

1. **API Keys**: Never log or expose API keys
2. **Input Validation**: Sanitize prompts before sending
3. **Rate Limiting**: Respect provider rate limits
4. **Timeout**: Always use context with timeout
5. **Error Messages**: Don't expose internal details

## Future Enhancements

- [ ] AWS Bedrock provider
- [ ] Google Vertex AI provider
- [ ] Local model management (download, update)
- [ ] Prompt templates system
- [ ] Response caching with Redis
- [ ] Distributed tracing (OpenTelemetry)
- [ ] Fine-tuning support
- [ ] Embedding generation
- [ ] Model comparison tools
- [ ] Cost tracking and optimization

## Questions & Decisions Needed

1. **Streaming Chat**: Should we support streaming multi-turn conversations?
   - **Decision**: Yes, but in Phase 4

2. **Model Management**: Should the package handle model downloads for Ollama?
   - **Decision**: No, users manage models with `ollama pull`

3. **Embeddings**: Include embedding generation in this package?
   - **Decision**: Future enhancement, separate interface

4. **Telemetry**: Should we collect anonymous usage stats?
   - **Decision**: No built-in telemetry, users can add via middleware

## Getting Started (For Claude Code)

To implement this project:

1. Start with Phase 1: Core Foundation
2. Create the basic interfaces first
3. Implement Ollama provider (it's already running locally)
4. Build simple CLI to test
5. Iterate from there

**First Files to Create**:
1. `provider.go` - Core interfaces
2. `types.go` - Request/Response types
3. `providers/ollama/ollama.go` - Ollama implementation
4. `client.go` - Factory pattern client
5. `cmd/llm/main.go` - Basic CLI

**Test Locally**:
```bash
# Make sure Ollama is running
ollama serve

# Make sure you have a model
ollama pull llama3.2

# Run your package
go run cmd/llm/main.go "Explain Go interfaces"
```