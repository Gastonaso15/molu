package openui

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	defaultGeminiBaseURL = "https://generativelanguage.googleapis.com"
	defaultGeminiModel   = "gemini-3.5-flash-lite"
	defaultClaudeBaseURL = "https://api.anthropic.com"
	defaultClaudeModel   = "claude-sonnet-4-20250514"
	defaultClaudeVersion = "2023-06-01"
	defaultOllamaBaseURL = "http://localhost:11434"
	defaultOllamaModel   = "qwen3.5:4b"
	defaultLLMTimeout    = 45 * time.Second
)

// LLMClient generates OpenUI Lang text from a system prompt and a user request.
type LLMClient interface {
	Generate(ctx context.Context, systemPrompt, userPrompt string) (string, error)
}

// GeminiClient calls Google's Gemini generateContent REST endpoint.
type GeminiClient struct {
	baseURL    string
	model      string
	apiKey     string
	httpClient *http.Client
}

// NewGeminiClient constructs a Gemini REST API client.
func NewGeminiClient(baseURL, model, apiKey string, timeout time.Duration) *GeminiClient {
	if strings.TrimSpace(baseURL) == "" {
		baseURL = defaultGeminiBaseURL
	}
	if strings.TrimSpace(model) == "" {
		model = defaultGeminiModel
	}
	if timeout <= 0 {
		timeout = defaultLLMTimeout
	}
	return &GeminiClient{
		baseURL:    strings.TrimRight(baseURL, "/"),
		model:      model,
		apiKey:     apiKey,
		httpClient: &http.Client{Timeout: timeout},
	}
}

// Generate sends systemPrompt and userPrompt to Gemini and returns the cleaned OpenUI Lang program.
func (c *GeminiClient) Generate(ctx context.Context, systemPrompt, userPrompt string) (string, error) {
	if strings.TrimSpace(c.apiKey) == "" {
		return "", errors.New("gemini: GEMINI_API_KEY is required")
	}
	endpoint := fmt.Sprintf("%s/v1beta/models/%s:generateContent", c.baseURL, url.PathEscape(c.model))
	payload := map[string]any{
		"system_instruction": map[string]any{
			"parts": []map[string]any{{"text": systemPrompt}},
		},
		"contents": []map[string]any{
			{
				"role":  "user",
				"parts": []map[string]any{{"text": userPrompt}},
			},
		},
		"generationConfig": map[string]any{
			"temperature": 0.2,
		},
	}
	headers := map[string]string{
		"x-goog-api-key": c.apiKey,
	}
	raw, err := postJSON(ctx, c.httpClient, endpoint, headers, payload)
	if err != nil {
		return "", fmt.Errorf("gemini: %w", err)
	}

	var resp struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		return "", fmt.Errorf("gemini: decode response: %w", err)
	}
	if len(resp.Candidates) == 0 {
		return "", errors.New("gemini: empty candidates in response")
	}
	var sb strings.Builder
	for _, part := range resp.Candidates[0].Content.Parts {
		sb.WriteString(part.Text)
	}
	out := strings.TrimSpace(StripCodeFences(sb.String()))
	if out == "" {
		return "", errors.New("gemini: response contained no text")
	}
	return out, nil
}

// ClaudeClient calls Anthropic's Messages API (/v1/messages).
type ClaudeClient struct {
	baseURL    string
	model      string
	apiKey     string
	maxTokens  int
	httpClient *http.Client
}

// NewClaudeClient constructs an Anthropic Messages API client.
func NewClaudeClient(baseURL, model, apiKey string, timeout time.Duration) *ClaudeClient {
	if strings.TrimSpace(baseURL) == "" {
		baseURL = defaultClaudeBaseURL
	}
	if strings.TrimSpace(model) == "" {
		model = defaultClaudeModel
	}
	if timeout <= 0 {
		timeout = defaultLLMTimeout
	}
	return &ClaudeClient{
		baseURL:    strings.TrimRight(baseURL, "/"),
		model:      model,
		apiKey:     apiKey,
		maxTokens:  4096,
		httpClient: &http.Client{Timeout: timeout},
	}
}

// Generate sends systemPrompt and userPrompt to Claude and returns the cleaned OpenUI Lang program.
func (c *ClaudeClient) Generate(ctx context.Context, systemPrompt, userPrompt string) (string, error) {
	if strings.TrimSpace(c.apiKey) == "" {
		return "", errors.New("claude: ANTHROPIC_API_KEY is required")
	}
	endpoint := c.baseURL + "/v1/messages"
	payload := map[string]any{
		"model":      c.model,
		"max_tokens": c.maxTokens,
		"system":     systemPrompt,
		"messages": []map[string]any{
			{"role": "user", "content": userPrompt},
		},
	}
	headers := map[string]string{
		"x-api-key":         c.apiKey,
		"anthropic-version": defaultClaudeVersion,
	}
	raw, err := postJSON(ctx, c.httpClient, endpoint, headers, payload)
	if err != nil {
		return "", fmt.Errorf("claude: %w", err)
	}

	var resp struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		return "", fmt.Errorf("claude: decode response: %w", err)
	}
	var sb strings.Builder
	for _, block := range resp.Content {
		if block.Type == "" || block.Type == "text" {
			sb.WriteString(block.Text)
		}
	}
	out := strings.TrimSpace(StripCodeFences(sb.String()))
	if out == "" {
		return "", errors.New("claude: response contained no text")
	}
	return out, nil
}

// OllamaClient calls a local Ollama /api/chat endpoint.
type OllamaClient struct {
	baseURL    string
	model      string
	httpClient *http.Client
}

// NewOllamaClient constructs an Ollama chat client.
func NewOllamaClient(baseURL, model string, timeout time.Duration) *OllamaClient {
	if strings.TrimSpace(baseURL) == "" {
		baseURL = defaultOllamaBaseURL
	}
	if strings.TrimSpace(model) == "" {
		model = defaultOllamaModel
	}
	if timeout <= 0 {
		timeout = defaultLLMTimeout
	}
	return &OllamaClient{
		baseURL:    strings.TrimRight(baseURL, "/"),
		model:      model,
		httpClient: &http.Client{Timeout: timeout},
	}
}

// Generate sends systemPrompt and userPrompt to Ollama and returns the cleaned OpenUI Lang program.
func (c *OllamaClient) Generate(ctx context.Context, systemPrompt, userPrompt string) (string, error) {
	endpoint := c.baseURL + "/api/chat"
	payload := map[string]any{
		"model": c.model,
		"messages": []map[string]any{
			{"role": "system", "content": systemPrompt},
			{"role": "user", "content": userPrompt},
		},
		"stream": false,
	}
	raw, err := postJSON(ctx, c.httpClient, endpoint, nil, payload)
	if err != nil {
		return "", fmt.Errorf("ollama: %w", err)
	}
	var resp struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		return "", fmt.Errorf("ollama: decode response: %w", err)
	}
	out := strings.TrimSpace(StripCodeFences(resp.Message.Content))
	if out == "" {
		return "", errors.New("ollama: response contained no text")
	}
	return out, nil
}

// NewLLMClientFromEnv creates an LLMClient from environment variables:
// OPENUI_LLM_PROVIDER (or OPENUI_LLM): gemini | claude | ollama.
// When omitted, auto-selects Gemini if GEMINI_API_KEY is set, or Claude if ANTHROPIC_API_KEY is set.
func NewLLMClientFromEnv(getenv func(string) string) (LLMClient, error) {
	provider := strings.ToLower(strings.TrimSpace(getenv("OPENUI_LLM_PROVIDER")))
	if provider == "" {
		provider = strings.ToLower(strings.TrimSpace(getenv("OPENUI_LLM")))
	}
	if provider == "" {
		switch {
		case strings.TrimSpace(getenv("GEMINI_API_KEY")) != "":
			provider = "gemini"
		case strings.TrimSpace(getenv("ANTHROPIC_API_KEY")) != "":
			provider = "claude"
		default:
			return nil, errors.New("missing LLM configuration: set OPENUI_LLM_PROVIDER (gemini|claude|ollama) and its API key")
		}
	}

	switch provider {
	case "gemini":
		key := strings.TrimSpace(getenv("GEMINI_API_KEY"))
		if key == "" {
			return nil, errors.New("GEMINI_API_KEY is required when OPENUI_LLM_PROVIDER=gemini")
		}
		return NewGeminiClient(getenv("OPENUI_GEMINI_BASE_URL"), getenv("OPENUI_GEMINI_MODEL"), key, defaultLLMTimeout), nil
	case "claude":
		key := strings.TrimSpace(getenv("ANTHROPIC_API_KEY"))
		if key == "" {
			return nil, errors.New("ANTHROPIC_API_KEY is required when OPENUI_LLM_PROVIDER=claude")
		}
		return NewClaudeClient(getenv("OPENUI_CLAUDE_BASE_URL"), getenv("OPENUI_CLAUDE_MODEL"), key, defaultLLMTimeout), nil
	case "ollama":
		return NewOllamaClient(getenv("OLLAMA_URL"), getenv("OLLAMA_MODEL"), defaultLLMTimeout), nil
	default:
		return nil, fmt.Errorf("unsupported OPENUI_LLM_PROVIDER %q (options: gemini, claude, ollama)", provider)
	}
}

func postJSON(ctx context.Context, client *http.Client, endpoint string, headers map[string]string, payload any) ([]byte, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		msg := strings.TrimSpace(string(raw))
		if len(msg) > 300 {
			msg = msg[:300] + "..."
		}
		return nil, fmt.Errorf("http %d: %s", resp.StatusCode, msg)
	}
	return raw, nil
}
