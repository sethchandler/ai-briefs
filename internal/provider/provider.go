package provider

import (
	"context"
	"fmt"
	"strings"


	"github.com/google/generative-ai-go/genai"
	openai "github.com/sashabaranov/go-openai"
	"google.golang.org/api/option"
)

type Provider interface {
	Generate(ctx context.Context, caseName, citation, model, systemPrompt, userTemplate string) (string, error)
}

// --- Gemini ---

type GeminiProvider struct {
	client *genai.Client
}

func NewGemini(apiKey string) (*GeminiProvider, error) {
	if apiKey == "" {
		return nil, fmt.Errorf("Gemini API Key is missing")
	}
	ctx := context.Background()
	client, err := genai.NewClient(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		return nil, err
	}
	return &GeminiProvider{client: client}, nil
}

func (g *GeminiProvider) Generate(ctx context.Context, caseName, citation, modelName, systemPrompt, userTemplate string) (string, error) {
	if modelName == "" || modelName == "default" {
		modelName = "gemini-3-flash-preview"
	}
	model := g.client.GenerativeModel(modelName)
	model.SystemInstruction = &genai.Content{
		Parts: []genai.Part{genai.Text(systemPrompt)},
	}

	prompt := fmt.Sprintf(userTemplate, caseName, citation)
	resp, err := model.GenerateContent(ctx, genai.Text(prompt))
	if err != nil {
		return "", err
	}
	if len(resp.Candidates) == 0 || len(resp.Candidates[0].Content.Parts) == 0 {
		return "", fmt.Errorf("empty response from Gemini")
	}

	// Simple text extraction
	var sb strings.Builder
	for _, part := range resp.Candidates[0].Content.Parts {
		if txt, ok := part.(genai.Text); ok {
			sb.WriteString(string(txt))
		}
	}
	return CleanResponse(sb.String()), nil
}

// --- OpenAI / OpenRouter ---

type OpenAIProvider struct {
	client *openai.Client
}

func NewOpenAI(apiKey, baseURL string) *OpenAIProvider {
	config := openai.DefaultConfig(apiKey)
	if baseURL != "" {
		config.BaseURL = baseURL
	}
	return &OpenAIProvider{client: openai.NewClientWithConfig(config)}
}

func (o *OpenAIProvider) Generate(ctx context.Context, caseName, citation, modelName, systemPrompt, userTemplate string) (string, error) {
	if modelName == "" || modelName == "default" {
		modelName = "gpt-5-mini"
	}
	prompt := fmt.Sprintf(userTemplate, caseName, citation)
	
	resp, err := o.client.CreateChatCompletion(
		ctx,
		openai.ChatCompletionRequest{
			Model: modelName,
			Messages: []openai.ChatCompletionMessage{
				{Role: openai.ChatMessageRoleSystem, Content: systemPrompt},
				{Role: openai.ChatMessageRoleUser, Content: prompt},
			},
		},
	)
	if err != nil {
		return "", err
	}
	return CleanResponse(resp.Choices[0].Message.Content), nil
}

// --- Helper ---

func CleanResponse(text string) string {
	text = strings.TrimSpace(text)
	text = strings.TrimPrefix(text, "```latex")
	text = strings.TrimPrefix(text, "```tex")
	text = strings.TrimPrefix(text, "```")
	text = strings.TrimSuffix(text, "```")
	return strings.TrimSpace(text)
}
