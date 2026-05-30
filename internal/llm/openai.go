package llm

import (
	"context"
	"fmt"

	"github.com/ddmfuhrmann/ai-shell/internal/config"
	openai "github.com/sashabaranov/go-openai"
)

type OpenAIProvider struct {
	client *openai.Client
	model  string
	name   string
}

func NewOpenAI(cfg config.OpenAIConfig) (*OpenAIProvider, error) {
	if cfg.APIKey == "" {
		return nil, fmt.Errorf("openai API key not set — add it to config or set OPENAI_API_KEY")
	}
	ocfg := openai.DefaultConfig(cfg.APIKey)
	if cfg.BaseURL != "" {
		ocfg.BaseURL = cfg.BaseURL
	}
	return &OpenAIProvider{
		client: openai.NewClientWithConfig(ocfg),
		model:  cfg.Model,
		name:   "openai",
	}, nil
}

func NewOllama(cfg config.OllamaConfig) (*OpenAIProvider, error) {
	baseURL := cfg.BaseURL
	if baseURL == "" {
		baseURL = "http://localhost:11434"
	}
	ocfg := openai.DefaultConfig("ollama")
	ocfg.BaseURL = baseURL + "/v1"
	return &OpenAIProvider{
		client: openai.NewClientWithConfig(ocfg),
		model:  cfg.Model,
		name:   "ollama",
	}, nil
}

func (p *OpenAIProvider) Name() string { return p.name }

func (p *OpenAIProvider) Suggest(ctx context.Context, query string, sc ShellContext) ([]Candidate, error) {
	prompt := buildPrompt(query, sc)

	resp, err := p.client.CreateChatCompletion(ctx, openai.ChatCompletionRequest{
		Model: p.model,
		Messages: []openai.ChatCompletionMessage{
			{Role: openai.ChatMessageRoleUser, Content: prompt},
		},
		MaxTokens: 1024,
	})
	if err != nil {
		return nil, err
	}

	if len(resp.Choices) == 0 {
		return nil, fmt.Errorf("no response from %s", p.name)
	}

	return parseCandidates(resp.Choices[0].Message.Content)
}

func (p *OpenAIProvider) ExtractValues(ctx context.Context, placeholder, rawOutput string) ([]string, error) {
	resp, err := p.client.CreateChatCompletion(ctx, openai.ChatCompletionRequest{
		Model: p.model,
		Messages: []openai.ChatCompletionMessage{
			{Role: openai.ChatMessageRoleUser, Content: extractValuesPrompt(placeholder, rawOutput)},
		},
		MaxTokens: 512,
	})
	if err != nil {
		return nil, err
	}
	if len(resp.Choices) == 0 {
		return nil, fmt.Errorf("no response from %s", p.name)
	}
	return splitLines(resp.Choices[0].Message.Content), nil
}

func (p *OpenAIProvider) SuggestResolver(ctx context.Context, placeholder, fullCommand string) (string, error) {
	resp, err := p.client.CreateChatCompletion(ctx, openai.ChatCompletionRequest{
		Model: p.model,
		Messages: []openai.ChatCompletionMessage{
			{Role: openai.ChatMessageRoleUser, Content: resolverPrompt(placeholder, fullCommand)},
		},
		MaxTokens: 256,
	})
	if err != nil {
		return "", err
	}
	if len(resp.Choices) == 0 {
		return "", fmt.Errorf("no response from %s", p.name)
	}
	return cleanResolverOutput(resp.Choices[0].Message.Content), nil
}
