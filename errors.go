package llm

import "fmt"

// Error types for the LLM package

// ErrInvalidProvider is returned when an unknown provider is specified
type ErrInvalidProvider struct {
	Provider string
}

func (e *ErrInvalidProvider) Error() string {
	return fmt.Sprintf("invalid provider: %s", e.Provider)
}

// ErrInvalidConfig is returned when configuration is invalid
type ErrInvalidConfig struct {
	Field   string
	Message string
}

func (e *ErrInvalidConfig) Error() string {
	return fmt.Sprintf("invalid config for %s: %s", e.Field, e.Message)
}

// ErrProviderUnavailable is returned when a provider cannot be reached
type ErrProviderUnavailable struct {
	Provider string
	Err      error
}

func (e *ErrProviderUnavailable) Error() string {
	return fmt.Sprintf("provider %s unavailable: %v", e.Provider, e.Err)
}

func (e *ErrProviderUnavailable) Unwrap() error {
	return e.Err
}

// ErrGenerationFailed is returned when text generation fails
type ErrGenerationFailed struct {
	Provider string
	Err      error
}

func (e *ErrGenerationFailed) Error() string {
	return fmt.Sprintf("generation failed for %s: %v", e.Provider, e.Err)
}

func (e *ErrGenerationFailed) Unwrap() error {
	return e.Err
}
