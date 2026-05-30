package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/ddmfuhrmann/ai-shell/internal/config"
	"github.com/ddmfuhrmann/ai-shell/internal/pipeline"
	"github.com/ddmfuhrmann/ai-shell/internal/shell"
	"github.com/spf13/cobra"
)

func main() {
	root := &cobra.Command{
		Use:   "ai <query...>",
		Short: "Turn natural language into shell commands",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load()
			if err != nil {
				return fmt.Errorf("config: %w", err)
			}

			providerFlag, _ := cmd.Flags().GetString("provider")
			if providerFlag != "" {
				cfg.Provider = providerFlag
			}

			dryRun, _ := cmd.Flags().GetBool("dry-run")
			query := strings.Join(args, " ")
			return pipeline.Run(context.Background(), query, cfg, dryRun)
		},
	}

	root.Flags().StringP("provider", "p", "", "override provider (anthropic|openai|ollama)")
	root.Flags().Bool("dry-run", false, "print command without executing")

	// ai init — print shell integration snippet
	initCmd := &cobra.Command{
		Use:   "init",
		Short: "Print shell integration snippet",
		Run: func(cmd *cobra.Command, _ []string) {
			sh := filepath.Base(os.Getenv("SHELL"))
			fmt.Println(shell.InitSnippet(sh))
		},
	}

	// ai config — show config path and current values
	configCmd := &cobra.Command{
		Use:   "config",
		Short: "Show config file path and current settings",
		RunE: func(cmd *cobra.Command, _ []string) error {
			fmt.Fprintf(os.Stderr, "Config file: %s\n\n", config.Path())
			cfg, err := config.Load()
			if err != nil {
				return err
			}
			fmt.Printf("provider = %q\n", cfg.Provider)
			fmt.Printf("[anthropic]\n  model = %q\n", cfg.Anthropic.Model)
			fmt.Printf("[openai]\n  model = %q\n  base_url = %q\n", cfg.OpenAI.Model, cfg.OpenAI.BaseURL)
			fmt.Printf("[ollama]\n  base_url = %q\n  model = %q\n", cfg.Ollama.BaseURL, cfg.Ollama.Model)
			fmt.Printf("[shell]\n  execution_mode = %q\n  confirm_always = %v\n", cfg.Shell.ExecutionMode, cfg.Shell.ConfirmAlways)
			return nil
		},
	}

	root.AddCommand(initCmd, configCmd)

	if err := root.Execute(); err != nil {
		os.Exit(1)
	}
}
