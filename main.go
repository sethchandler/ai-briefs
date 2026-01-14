package main

import (
	"context"
	"encoding/csv"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/ai-briefs/cli/internal/provider"
)

func toSnakeCase(str string) string {
	str = strings.ToLower(str)
	str = strings.ReplaceAll(str, " ", "_")
	str = strings.ReplaceAll(str, ".", "")
	return str
}

func main() {
	filePath := flag.String("file", "", "Path to the CSV file")
	outputDir := flag.String("output", "Tex", "Output directory")
	provName := flag.String("provider", "gemini", "AI Provider: gemini, openai, claude, openrouter")
	modelName := flag.String("model", "default", "Model name")
	apiKey := flag.String("api-key", "", "API Key (optional if env var set)")
	sysPromptPath := flag.String("system-prompt", "system_prompt.txt", "Path to system prompt file")
	userPromptPath := flag.String("user-prompt", "user_prompt.txt", "Path to user prompt template file")
	flag.Parse()

	if *filePath == "" {
		fmt.Println("Usage: ai-briefs --file cases.csv [options]")
		flag.PrintDefaults()
		os.Exit(1)
	}

	// 1. Read CSV
	f, err := os.Open(*filePath)
	if err != nil {
		log.Fatalf("Failed to open file: %v", err)
	}
	defer f.Close()

	reader := csv.NewReader(f)
	records, err := reader.ReadAll()
	if err != nil {
		log.Fatalf("Failed to read CSV: %v", err)
	}

	// Find headers
	headers := make(map[string]int)
	for i, h := range records[0] {
		headers[strings.ToLower(strings.TrimSpace(h))] = i
	}

	caseIdx, ok := headers["case_name"]
	if !ok {
		caseIdx, ok = headers["case"]
	}
	if !ok {
		log.Fatal("Column 'case_name' or 'case' not found in CSV")
	}

	citeIdx, ok := headers["citation"]
	if !ok {
		citeIdx = -1 // optional
	}

	// 2. Setup Provider
	var ai provider.Provider
	key := *apiKey

	switch *provName {
	case "gemini":
		if key == "" {
			key = os.Getenv("GOOGLE_API_KEY")
		}
		p, err := provider.NewGemini(key)
		if err != nil {
			log.Fatalf("Failed to init Gemini: %v", err)
		}
		ai = p
	case "openai":
		if key == "" {
			key = os.Getenv("OPENAI_API_KEY")
		}
		ai = provider.NewOpenAI(key, "")
	case "openrouter":
		if key == "" {
			key = os.Getenv("OPENROUTER_API_KEY")
		}
		ai = provider.NewOpenAI(key, "https://openrouter.ai/api/v1")
	case "claude":
		log.Fatal("Claude support not yet fully implemented in this minimal Go version (needs SDK). Use OpenRouter with Anthropic model.")
	default:
		log.Fatalf("Unknown provider: %s", *provName)
	}

	if err := os.MkdirAll(*outputDir, 0755); err != nil {
		log.Fatal(err)
	}


	// 3. Load Prompts
	sysBytes, err := os.ReadFile(*sysPromptPath)
	if err != nil {
		log.Fatalf("Failed to read system prompt from %s: %v", *sysPromptPath, err)
	}
	userBytes, err := os.ReadFile(*userPromptPath)
	if err != nil {
		log.Fatalf("Failed to read user prompt from %s: %v", *userPromptPath, err)
	}
	sysPrompt := string(sysBytes)
	userTemplate := string(userBytes)

	// 4. Process
	fmt.Printf("Processing %d cases...\n", len(records)-1)
	for i, row := range records {
		if i == 0 {
			continue // skip header
		}
		caseName := strings.TrimSpace(row[caseIdx])
		citation := ""
		if citeIdx != -1 && citeIdx < len(row) {
			citation = strings.TrimSpace(row[citeIdx])
		}

		fmt.Printf("[%d/%d] Generating: %s...\n", i, len(records)-1, caseName)

		content, err := ai.Generate(context.Background(), caseName, citation, *modelName, sysPrompt, userTemplate)
		if err != nil {
			fmt.Printf("  ERROR: %v\n", err)
			continue
		}

		outName := toSnakeCase(caseName) + ".tex"
		outPath := filepath.Join(*outputDir, outName)
		if err := os.WriteFile(outPath, []byte(content), 0644); err != nil {
			fmt.Printf("  ERROR writing file: %v\n", err)
		} else {
			fmt.Printf("  Saved to %s\n", outPath)
		}
		
		time.Sleep(500 * time.Millisecond) // Rate limit kindness
	}
}
