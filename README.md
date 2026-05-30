# ai-shell

> ⚠️ **Experiment** — this is a personal exploration of ideas. There are no guarantees of stability, edge case coverage, or ongoing support. Use at your own risk.

`ai` is a CLI that turns natural language into reviewable shell commands. You describe what you want to do, the model suggests options, you pick one, placeholders are resolved automatically, and the command appears ready in your shell buffer for you to execute.

```
ai how do I delete a docker image?

  ▸ docker rmi <image>        Remove a Docker image
    docker image prune -a     Remove all unused images

  Select image
  ▸ postgres:16  —  512MB  2 weeks ago
    node:20-alpine —  180MB  3 weeks ago

$ docker rmi 'postgres:16'   ← appears in shell buffer, press Enter to run
```

---

## Installation

### Prerequisites

- Go 1.22+
- An LLM provider (see below)
- zsh (recommended) or bash

### Build

```bash
git clone https://github.com/ddmfuhrmann/ai-shell
cd ai-shell
go build ./cmd/ai/
cp ai ~/.local/bin/ai   # or any directory in your PATH
```

### Shell integration

The binary prints the final command to stdout. To have it appear in the terminal buffer (ready to edit and execute), add the wrapper function to your shell:

```bash
ai init >> ~/.zshrc && source ~/.zshrc
```

This adds the following to `~/.zshrc`:

```zsh
_ai_impl() {
  case "$1" in
    init|config|help|completion|-h|--help)
      command ai "$@"
      ;;
    *)
      cmd=$(command ai "$@")
      [ -n "$cmd" ] && print -z "$cmd"
      ;;
  esac
}
alias ai='noglob _ai_impl'
```

> `noglob` is required so that characters like `?` and `*` are not expanded by the shell before reaching the program.

---

## Configuration

The config file lives at `~/.config/ai-shell/config.toml` (created automatically on first run).

```toml
provider = "ollama"   # anthropic | openai | ollama

[anthropic]
api_key = ""          # or via ANTHROPIC_API_KEY
model   = "claude-sonnet-4-6"

[openai]
api_key  = ""         # or via OPENAI_API_KEY
model    = "gpt-4o-mini"
base_url = ""         # compatible with any OpenAI-compatible endpoint

[ollama]
base_url = "http://localhost:11434"
model    = "gemma3:4b"

[shell]
execution_mode = "print"   # print | exec | clipboard
confirm_always = false
```

### Ollama (local, free)

```bash
brew install ollama
ollama run gemma3:4b   # downloads and starts the model
```

Set `provider = "ollama"` and `model = "gemma3:4b"` in the config. Tested with **gemma3:4b**.

---

## Usage

```bash
ai <query>                    # natural language query
ai -p ollama <query>          # override provider
ai --dry-run <query>          # print command without executing
ai config                     # show current configuration
ai init                       # print the shell integration snippet
```

---

## Placeholder resolution

When a generated command contains a `<placeholder>`, the program tries to resolve it automatically before asking:

| Placeholder | Source |
|---|---|
| `<container>`, `<container_id>` | `docker ps -a` |
| `<image>` | `docker images` |
| `<branch>` | `git branch` |
| `<remote>` | `git remote` |
| `<pod>` | `kubectl get pods` |
| `<namespace>` | `kubectl get namespaces` |
| `<context>`, `<cluster>` | `kubectl config get-contexts` |
| `<project>`, `<project_id>` | `gcloud projects list` |
| `<region>`, `<zone>` | `gcloud compute regions list` |
| `<cluster>` (GKE) | `gcloud container clusters list` |
| `<function>` (Cloud Functions) | `gcloud functions list` |
| `<bucket>` (GCS) | `gsutil ls` |
| `<bucket>` (S3) | `aws s3 ls` |
| `<profile>` | `aws configure list-profiles` |
| `<instance>`, `<instance_id>` | `aws ec2 describe-instances` |
| `<stack>` | `aws cloudformation list-stacks` |
| `<function>` (Lambda) | `aws lambda list-functions` |
| `<process>`, `<pid>` | `ps` |

If no resolver covers the placeholder, the program asks the LLM which command to run to list valid values — you confirm before it executes. If you decline, you type the value manually.

---

## Architecture

### ADR 1 — Shell integration via stdout + wrapper function

**Context:** A subprocess cannot modify the parent shell's state (variables, `cd`, etc.).

**Decision:** The binary only prints the final command to stdout. A shell wrapper captures it via `$()` and uses `print -z` (zsh) to place the command in the readline buffer — the user sees it, can edit it, and presses Enter to run.

**Consequence:** Requires a one-time manual wrapper setup. Commands that affect shell state (`cd`, `export`) work correctly because they are executed by the shell itself.

---

### ADR 2 — Multi-provider with a single interface

**Context:** Different users have access to different LLMs (paid API, local, etc.).

**Decision:** A `Provider` interface with two methods: `Suggest` (generates candidates) and `SuggestResolver` / `ExtractValues` (resolves placeholders). Anthropic, OpenAI, and Ollama all implement the same interface — Ollama reuses the OpenAI client pointed at `localhost:11434`.

**Consequence:** Switching providers is a one-line config change. Tested with Ollama + gemma3:4b as a free local alternative.

---

### ADR 3 — Cascading placeholder resolution

**Context:** Generated commands contain unknown values (`<container>`, `<branch>`, etc.) that need to be filled in before executing.

**Decision:** Three layers in order: (1) local registry with per-tool resolvers (docker, git, k8s, gcloud, aws) — fast, offline, free; (2) LLM suggests a resolution command — user confirms before it runs; (3) manual text input as a final fallback.

**Consequence:** Common cases are resolved without extra interaction. Uncommon cases have a reasonable fallback. The user retains control over any command executed automatically.

---

### ADR 4 — Lipgloss renderer targeting stderr to preserve colors

**Context:** Lipgloss detects color support via stdout. Since stdout is captured by the shell wrapper via `$()`, it was detected as a non-TTY and colors were disabled.

**Decision:** Create a `lipgloss.NewRenderer(os.Stderr)` and use `renderer.NewStyle()` for all TUI components, forcing color detection against stderr (which always points to the terminal).

**Consequence:** Colors work correctly regardless of how the binary is invoked.

---

## Co-authorship

This project was developed in collaboration with **Claude Sonnet 4.6** (Anthropic).

---

## License

MIT
