package openui

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestGeminiClient_GenerateAndErrors(t *testing.T) {
	var gotPath, gotAPIKey string
	var gotPayload map[string]any

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotAPIKey = r.Header.Get("x-goog-api-key")
		_ = json.NewDecoder(r.Body).Decode(&gotPayload)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"candidates": [{
				"content": {
					"parts": [{"text": "` + "```openui\\nroot = Stack([hdr])\\nhdr = CardHeader(\\\"Hola\\\")\\n```" + `"}]
				}
			}]
		}`))
	}))
	defer ts.Close()

	client := NewGeminiClient(ts.URL, "", "gem-key-123", 2*time.Second)
	out, err := client.Generate(context.Background(), "SYS_PROMPT", "USER_QUERY")
	if err != nil {
		t.Fatalf("Gemini Generate: %v", err)
	}
	if gotPath != "/v1beta/models/gemini-3.5-flash-lite:generateContent" {
		t.Errorf("unexpected path %q", gotPath)
	}
	if gotAPIKey != "gem-key-123" {
		t.Errorf("expected x-goog-api-key gem-key-123, got %q", gotAPIKey)
	}
	if sys, _ := gotPayload["system_instruction"].(map[string]any); sys == nil {
		t.Errorf("expected system_instruction in payload: %v", gotPayload)
	}
	if !strings.HasPrefix(out, "root = Stack") || strings.Contains(out, "```") {
		t.Errorf("expected stripped OpenUI Lang program, got %q", out)
	}

	// Parse verifies the returned program is valid OpenUI Lang.
	parsed := Parse(out)
	if len(parsed.Errors) != 0 || parsed.Root == nil || parsed.Root.Type != "Stack" {
		t.Fatalf("expected valid Stack tree from Gemini output, got root=%+v errors=%v", parsed.Root, parsed.Errors)
	}

	// HTTP error
	errSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "quota exceeded", http.StatusTooManyRequests)
	}))
	defer errSrv.Close()
	if _, err := NewGeminiClient(errSrv.URL, "", "k", time.Second).Generate(context.Background(), "s", "u"); err == nil {
		t.Fatal("expected error on HTTP 429")
	}

	// Empty candidates
	emptySrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"candidates":[]}`))
	}))
	defer emptySrv.Close()
	if _, err := NewGeminiClient(emptySrv.URL, "", "k", time.Second).Generate(context.Background(), "s", "u"); err == nil {
		t.Fatal("expected error on empty Gemini candidates")
	}
}

func TestClaudeClient_GenerateAndErrors(t *testing.T) {
	var gotPath, gotKey, gotVersion string
	var gotPayload map[string]any

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotKey = r.Header.Get("x-api-key")
		gotVersion = r.Header.Get("anthropic-version")
		_ = json.NewDecoder(r.Body).Decode(&gotPayload)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"content": [
				{"type": "text", "text": "root = CardHeader(\"Desde Claude\")"}
			]
		}`))
	}))
	defer ts.Close()

	client := NewClaudeClient(ts.URL, "claude-sonnet-4-20250514", "ant-key-456", 2*time.Second)
	out, err := client.Generate(context.Background(), "SYS_PROMPT", "USER_QUERY")
	if err != nil {
		t.Fatalf("Claude Generate: %v", err)
	}
	if gotPath != "/v1/messages" {
		t.Errorf("unexpected path %q", gotPath)
	}
	if gotKey != "ant-key-456" {
		t.Errorf("expected x-api-key ant-key-456, got %q", gotKey)
	}
	if gotVersion == "" {
		t.Error("expected anthropic-version header")
	}
	if gotPayload["system"] != "SYS_PROMPT" {
		t.Errorf("expected system prompt in payload, got %v", gotPayload["system"])
	}
	if out != `root = CardHeader("Desde Claude")` {
		t.Errorf("unexpected output %q", out)
	}

	// HTTP error
	errSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
	}))
	defer errSrv.Close()
	if _, err := NewClaudeClient(errSrv.URL, "", "k", time.Second).Generate(context.Background(), "s", "u"); err == nil {
		t.Fatal("expected error on HTTP 401")
	}
}

func TestNewLLMClientFromEnv(t *testing.T) {
	envMap := func(m map[string]string) func(string) string {
		return func(k string) string { return m[k] }
	}

	if _, err := NewLLMClientFromEnv(envMap(map[string]string{})); err == nil {
		t.Fatal("expected error when no provider or API key is set")
	}
	if _, err := NewLLMClientFromEnv(envMap(map[string]string{"OPENUI_LLM_PROVIDER": "gemini"})); err == nil {
		t.Fatal("expected error when gemini selected without GEMINI_API_KEY")
	}
	if _, err := NewLLMClientFromEnv(envMap(map[string]string{"OPENUI_LLM_PROVIDER": "claude"})); err == nil {
		t.Fatal("expected error when claude selected without ANTHROPIC_API_KEY")
	}
	if _, err := NewLLMClientFromEnv(envMap(map[string]string{"OPENUI_LLM_PROVIDER": "unknown"})); err == nil {
		t.Fatal("expected error on unknown provider")
	}

	c, err := NewLLMClientFromEnv(envMap(map[string]string{"GEMINI_API_KEY": "g-key"}))
	if err != nil {
		t.Fatalf("auto-detect gemini: %v", err)
	}
	gc, ok := c.(*GeminiClient)
	if !ok {
		t.Fatalf("expected *GeminiClient, got %T", c)
	}
	if gc.model != "gemini-3.5-flash-lite" {
		t.Fatalf("expected default Gemini model gemini-3.5-flash-lite, got %q", gc.model)
	}

	c, err = NewLLMClientFromEnv(envMap(map[string]string{"OPENUI_LLM": "claude", "ANTHROPIC_API_KEY": "c-key"}))
	if err != nil {
		t.Fatalf("explicit claude via OPENUI_LLM: %v", err)
	}
	if _, ok := c.(*ClaudeClient); !ok {
		t.Fatalf("expected *ClaudeClient, got %T", c)
	}

	c, err = NewLLMClientFromEnv(envMap(map[string]string{"OPENUI_LLM_PROVIDER": "ollama", "OLLAMA_MODEL": "qwen3.5:4b"}))
	if err != nil {
		t.Fatalf("ollama: %v", err)
	}
	if _, ok := c.(*OllamaClient); !ok {
		t.Fatalf("expected *OllamaClient, got %T", c)
	}
}
