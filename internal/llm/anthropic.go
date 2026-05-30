package llm

import (
	"context"
	"fmt"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
	"github.com/ddmfuhrmann/ai-shell/internal/config"
)

type AnthropicProvider struct {
	client *anthropic.Client
	model  string
}

func NewAnthropic(cfg config.AnthropicConfig) (*AnthropicProvider, error) {
	if cfg.APIKey == "" {
		return nil, fmt.Errorf("anthropic API key not set — add it to config or set ANTHROPIC_API_KEY")
	}
	client := anthropic.NewClient(option.WithAPIKey(cfg.APIKey))
	return &AnthropicProvider{client: &client, model: cfg.Model}, nil
}

func (p *AnthropicProvider) Name() string { return "anthropic" }

func (p *AnthropicProvider) Suggest(ctx context.Context, query string, sc ShellContext) ([]Candidate, error) {
	msg, err := p.client.Messages.New(ctx, anthropic.MessageNewParams{
		Model:     anthropic.Model(p.model),
		MaxTokens: 1024,
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(anthropic.NewTextBlock(buildPrompt(query, sc))),
		},
	})
	if err != nil {
		return nil, err
	}

	for _, block := range msg.Content {
		if block.Type == "text" {
			return parseCandidates(block.Text)
		}
	}
	return nil, fmt.Errorf("no response")
}

func (p *AnthropicProvider) ExtractValues(ctx context.Context, placeholder, rawOutput string) ([]string, error) {
	msg, err := p.client.Messages.New(ctx, anthropic.MessageNewParams{
		Model:     anthropic.Model(p.model),
		MaxTokens: 512,
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(anthropic.NewTextBlock(extractValuesPrompt(placeholder, rawOutput))),
		},
	})
	if err != nil {
		return nil, err
	}
	for _, block := range msg.Content {
		if block.Type == "text" {
			return splitLines(block.Text), nil
		}
	}
	return nil, fmt.Errorf("no response")
}

func (p *AnthropicProvider) SuggestResolver(ctx context.Context, placeholder, fullCommand string) (string, error) {
	msg, err := p.client.Messages.New(ctx, anthropic.MessageNewParams{
		Model:     anthropic.Model(p.model),
		MaxTokens: 256,
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(anthropic.NewTextBlock(resolverPrompt(placeholder, fullCommand))),
		},
	})
	if err != nil {
		return "", err
	}
	for _, block := range msg.Content {
		if block.Type == "text" {
			return cleanResolverOutput(block.Text), nil
		}
	}
	return "", fmt.Errorf("no response")
}
