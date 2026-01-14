# AI Case Brief Generator

**A simple tool for Law Professors and Students to generate rigorous, 9-part case briefs using Advanced AI.**

This tool takes a list of cases (in a CSV file) and produces publication-quality LaTeX chapters, analyzing each case with the specific pedagogical structure required for law school teaching.

## Quick Start

**You do NOT need to install anything or be a programmer.**

1.  **Download** the binary for your computer from the `bin/` folder above:
    *   **Windows**: `bin/ai-briefs-windows-amd64.exe`
    *   **Mac (M1/M2/M3)**: `bin/ai-briefs-mac-arm64`
    *   **Mac (Intel)**: `bin/ai-briefs-mac-intel`
    *   **Linux**: `bin/ai-briefs-linux-amd64`
2.  **Get an API Key**: We recommend [OpenRouter](https://openrouter.ai) as it allows access to all top-tier models (Claude, GPT, Gemini) with one key.
3.  **Run it**: Open your terminal/command prompt and run the file.

### Example Commands

**Default (Gemini 3 Flash Preview)**:
```bash
./ai-briefs-mac-arm64 --file cases.csv --api-key "your-key-here"
```

**Using Anthropic Claude 4.5 Sonnet**:
```bash
./ai-briefs-mac-arm64 --file cases.csv --provider openrouter --model claude-sonnet-4.5 --api-key "your-key-here"
```

**Using OpenAI GPT-5 Mini**:
```bash
./ai-briefs-mac-arm64 --file cases.csv --provider openai --model gpt-5-mini --api-key "your-key-here"
```

## Supported Models (2026)

This tool is optimized for the following latest-generation models. You can specify these using the `--model` flag.

### Anthropic (via OpenRouter)
*   **`claude-sonnet-4.5`** (Recommended Default): The best balance of rigorous legal reasoning and speed.
*   `claude-opus-4.5`: Maximum reasoning capability for complex cases.
*   `claude-haiku-4.5`: Extremely fast and cheap.

### Google Gemini
*   **`gemini-3-flash-preview`** (Default): Fast, massive context window.
*   `gemini-3-pro-preview`: Higher reasoning tier.
*   `gemini-2.5-flash-lite`: Legacy speed options.

### OpenAI
*   **`gpt-5-mini`** (Default): Fast, capable reasoning.
*   `gpt-5.2`: The heavy-lifter for deep nuance.
*   `gpt-oss-120b`: Open source alternative.

## Customization

You can change the AI's instructions without downloading a new version. Just edit these two text files in the same folder as the tool:
*   `system_prompt.txt`: The "System Instructions" (rules, formatting, 9-section structure).
*   `user_prompt.txt`: The template for requesting a specific case.

## Documentation

For a complete, step-by-step guide on how to use this tool, create CSVs, and compile the Book in Overleaf, please read the **[User Guide](docs/USER_GUIDE.md)** or the **[PDF Manual](docs/USER_GUIDE.tex)**.
