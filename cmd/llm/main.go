package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/jbarlas/llm-go"
	"github.com/jbarlas/llm-go/providers/anthropic"
	"github.com/jbarlas/llm-go/providers/ollama"
)

func main() {
	// Define flags
	provider := flag.String("provider", "ollama", "LLM provider (ollama, anthropic)")
	model := flag.String("model", "llama3.2", "Model to use (e.g., llama3.2 for Ollama, claude-3-5-sonnet-20241022 for Anthropic)")
	temperature := flag.Float64("temperature", 0.7, "Sampling temperature (0.0-2.0)")
	maxTokens := flag.Int("max-tokens", 1000, "Maximum tokens to generate")
	stream := flag.Bool("stream", false, "Stream output")
	systemPrompt := flag.String("system", "", "System prompt")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s [options] <prompt>\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "A simple CLI tool for interacting with LLMs.\n\n")
		fmt.Fprintf(os.Stderr, "Options:\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nExamples:\n")
		fmt.Fprintf(os.Stderr, "  %s \"Explain Go interfaces\"\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s --stream \"Tell me a story\"\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s --model llama3.2 --temperature 0.9 \"Write a haiku\"\n", os.Args[0])
	}

	flag.Parse()

	// Get prompt from remaining arguments
	if flag.NArg() < 1 {
		fmt.Fprintf(os.Stderr, "Error: prompt is required\n\n")
		flag.Usage()
		os.Exit(1)
	}

	prompt := strings.Join(flag.Args(), " ")

	// Create provider based on provider flag
	var llmProvider llm.Provider
	var err error

	switch *provider {
	case "ollama":
		// Get Ollama URL from environment or use default
		ollamaURL := os.Getenv("OLLAMA_URL")
		if ollamaURL == "" {
			ollamaURL = "http://localhost:11434"
		}

		llmProvider, err = ollama.New(ollama.Config{
			BaseURL: ollamaURL,
			Model:   *model,
			Timeout: 30 * time.Second,
		})
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error creating Ollama provider: %v\n", err)
			os.Exit(1)
		}

	case "anthropic":
		// Get API key from environment
		apiKey := os.Getenv("ANTHROPIC_API_KEY")
		if apiKey == "" {
			fmt.Fprintf(os.Stderr, "Error: ANTHROPIC_API_KEY environment variable is required\n")
			os.Exit(1)
		}

		llmProvider, err = anthropic.New(anthropic.Config{
			APIKey:  apiKey,
			Model:   *model,
			Timeout: 30 * time.Second,
		})
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error creating Anthropic provider: %v\n", err)
			os.Exit(1)
		}

	default:
		fmt.Fprintf(os.Stderr, "Error: unsupported provider: %s\n", *provider)
		fmt.Fprintf(os.Stderr, "Supported providers: ollama, anthropic\n")
		os.Exit(1)
	}

	// Create client
	client := llm.NewClient(llmProvider)

	// Build request
	req := llm.GenerateRequest{
		Prompt:       prompt,
		Temperature:  *temperature,
		MaxTokens:    *maxTokens,
		SystemPrompt: *systemPrompt,
	}

	ctx := context.Background()

	// Generate response
	if *stream {
		// Streaming mode
		err = client.Stream(ctx, req, func(chunk string) error {
			fmt.Print(chunk)
			return nil
		})
		fmt.Println() // Add newline at end
	} else {
		// Non-streaming mode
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
