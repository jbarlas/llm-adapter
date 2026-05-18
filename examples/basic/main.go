package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/jbarlas/llm-go"
	"github.com/jbarlas/llm-go/providers/anthropic"
	"github.com/jbarlas/llm-go/providers/ollama"
)

func main() {
	// Create an Ollama provider
	provider, err := ollama.New(ollama.Config{
		BaseURL: "http://localhost:11434",
		Model:   "llama3.2",
		Timeout: 30 * time.Second,
	})
	if err != nil {
		log.Fatalf("Failed to create provider: %v", err)
	}

	// Create a client
	client := llm.NewClient(provider)

	// Example 1: Simple generation
	fmt.Println("=== Example 1: Simple Generation ===")
	ctx := context.Background()
	resp, err := client.Generate(ctx, llm.GenerateRequest{
		Prompt:      "Explain what Go interfaces are in one sentence",
		Temperature: 0.7,
		MaxTokens:   100,
	})
	if err != nil {
		log.Fatalf("Generation failed: %v", err)
	}
	fmt.Printf("Response: %s\n\n", resp.Text)

	// Example 2: With system prompt
	fmt.Println("=== Example 2: With System Prompt ===")
	resp, err = client.Generate(ctx, llm.GenerateRequest{
		Prompt:       "What is 2+2?",
		SystemPrompt: "You are a helpful math tutor. Always explain your reasoning.",
		Temperature:  0.5,
		MaxTokens:    100,
	})
	if err != nil {
		log.Fatalf("Generation failed: %v", err)
	}
	fmt.Printf("Response: %s\n\n", resp.Text)

	// Example 3: Streaming
	fmt.Println("=== Example 3: Streaming ===")
	err = client.Stream(ctx, llm.GenerateRequest{
		Prompt:      "Count from 1 to 5",
		Temperature: 0.7,
		MaxTokens:   50,
	}, func(chunk string) error {
		fmt.Print(chunk)
		return nil
	})
	if err != nil {
		log.Fatalf("Streaming failed: %v", err)
	}
	fmt.Println("\n")

	// Example 4: Chat conversation
	fmt.Println("=== Example 4: Chat Conversation ===")
	messages := []llm.Message{
		{Role: "user", Content: "What is Go?"},
		{Role: "assistant", Content: "Go is a statically typed, compiled programming language designed at Google."},
		{Role: "user", Content: "What makes it special?"},
	}
	chatResp, err := client.Chat(ctx, messages,
		llm.WithTemperature(0.7),
		llm.WithMaxTokens(100),
	)
	if err != nil {
		log.Fatalf("Chat failed: %v", err)
	}
	fmt.Printf("Response: %s\n", chatResp.Text)

	// Example 5: Using Anthropic provider (if API key is set)
	if apiKey := os.Getenv("ANTHROPIC_API_KEY"); apiKey != "" {
		fmt.Println("\n=== Example 5: Anthropic Provider ===")
		anthropicProvider, err := anthropic.New(anthropic.Config{
			APIKey:  apiKey,
			Model:   "claude-3-5-sonnet-20241022",
			Timeout: 30 * time.Second,
		})
		if err != nil {
			log.Fatalf("Failed to create Anthropic provider: %v", err)
		}

		anthropicClient := llm.NewClient(anthropicProvider)

		resp, err := anthropicClient.Generate(ctx, llm.GenerateRequest{
			Prompt:       "Explain the difference between Go and Python in one sentence",
			Temperature:  0.7,
			MaxTokens:    100,
			SystemPrompt: "You are a programming language expert",
		})
		if err != nil {
			log.Fatalf("Anthropic generation failed: %v", err)
		}
		fmt.Printf("Response: %s\n", resp.Text)
		fmt.Printf("Tokens used: %d\n", resp.TokensUsed)
	}
}
