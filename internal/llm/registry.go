package llm

import (
	"fmt"

	"github.com/ddmfuhrmann/ai-shell/internal/config"
)

func NewProvider(cfg *config.Config) (Provider, error) {
	switch cfg.Provider {
	case "anthropic":
		return NewAnthropic(cfg.Anthropic)
	case "openai":
		return NewOpenAI(cfg.OpenAI)
	case "ollama":
		return NewOllama(cfg.Ollama)
	default:
		return nil, fmt.Errorf("unknown provider %q — valid options: anthropic, openai, ollama", cfg.Provider)
	}
}
