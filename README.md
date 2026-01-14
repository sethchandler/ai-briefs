# Legal Case Brief Generator

A lightning-fast, single-binary CLI tool used to generate detailed, LaTeX-formatted legal case briefs using various AI providers. It automates the creation of traditional 1L briefs with added analysis, examples, and critiques.

## Features

- **Multi-Provider Support**: Works natively with Google Gemini, OpenAI, and OpenRouter (accessing Claude, Grok, Llama, etc.).
- **LaTeX Output**: Generates clean, modular `.tex` chapters ready for inclusion in larger documents.
- **Fast & Static**: Written in Go, compiles to a single binary with no runtime dependencies.
- **Detailed Analysis**: Prompts the AI for 8 distinct sections including Voting, Analysis, Future Examples, and Critical Review.

## Installation

### NixOS (Recommended)
This project includes a `shell.nix` for reproducible builds.

1. Enter the development shell:
   ```bash
   nix-shell
   ```
2. Build the binary:
   ```bash
   go build -o ai-briefs main.go
   ```

### Conventional Linux/macOS
Requires [Go 1.21+](https://go.dev/doc/install) installed on your system.

1. Clone the repository:
   ```bash
   git clone <repo_url>
   cd ai-briefs
   ```
2. Build the binary:
   ```bash
   go mod tidy
   go build -o ai-briefs main.go
   ```

## Usage

Run the binary against a CSV file containing case names.

```bash
./ai-briefs --file <path_to_csv> [options]
```

### Input Format
The CSV should minimally have a header and a column for the case name.
```csv
case_name,citation
Marbury v. Madison,5 U.S. 137
```

### Options

| Flag | Description | Default |
|------|-------------|---------|
| `--file` | Path to the input CSV file (Required) | - |
| `--output` | Directory to save generated `.tex` files | `Tex` |
| `--provider` | AI Provider: `gemini`, `openai`, `openrouter` | `gemini` |
| `--model` | Specific model ID (e.g., `gpt-4o`, `x-ai/grok-4.1`) | `default` |
| `--api-key` | API Key (overrides env vars) | - |
| `--system-prompt` | Path to custom system instructions | `system_prompt.txt` |
| `--user-prompt` | Path to custom user template | `user_prompt.txt` |

### Environment Variables
You can set these instead of passing `--api-key` every time:
- `GOOGLE_API_KEY`
- `OPENAI_API_KEY`
- `OPENROUTER_API_KEY`

## Documentation & Guide

For a detailed walkthrough for non-programmers, please see the **[User Guide](docs/USER_GUIDE.md)** (also available as a printable [PDF source](docs/USER_GUIDE.tex)).

## Customization

You can customize the AI's behavior by editing the two text files in the root directory:
1.  `system_prompt.txt`: The system instructions (LaTeX rules, section structure).
2.  `user_prompt.txt`: The user template (how the case is presented).

## Repository Structure

- `docs/`: Comprehensive User Guides.
- `examples/`: Example CSV inputs and LaTeX templates.
- `scripts/`: Helper scripts for build and PDF generation.
- `internal/`: Go source code.

