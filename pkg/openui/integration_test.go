package openui

import (
	"context"
	"os"
	"testing"
	"time"
)

// TestLLMIntegration runs end-to-end prompt -> LLM -> Parse validation when
// explicitly enabled via OPENUI_LLM_PROVIDER / OPENUI_LLM, GEMINI_API_KEY,
// ANTHROPIC_API_KEY or OLLAMA_MODEL. It skips cleanly when unconfigured.
func TestLLMIntegration(t *testing.T) {
	if os.Getenv("OPENUI_LLM_PROVIDER") == "" &&
		os.Getenv("OPENUI_LLM") == "" &&
		os.Getenv("GEMINI_API_KEY") == "" &&
		os.Getenv("ANTHROPIC_API_KEY") == "" &&
		os.Getenv("OLLAMA_MODEL") == "" {
		t.Skip("set OPENUI_LLM_PROVIDER (gemini|claude|ollama) or an API key to run live LLM integration")
	}

	env := os.Getenv
	if os.Getenv("OPENUI_LLM_PROVIDER") == "" && os.Getenv("OPENUI_LLM") == "" && os.Getenv("OLLAMA_MODEL") != "" &&
		os.Getenv("GEMINI_API_KEY") == "" && os.Getenv("ANTHROPIC_API_KEY") == "" {
		env = func(k string) string {
			if k == "OPENUI_LLM_PROVIDER" {
				return "ollama"
			}
			return os.Getenv(k)
		}
	}

	client, err := NewLLMClientFromEnv(env)
	if err != nil {
		t.Skipf("LLM client unavailable: %v", err)
	}

	candidates := []ToolCandidate{
		{Name: "walk", Description: "Walk a state machine", InputSchema: map[string]any{"machine_id": "string", "input": "string"}, Primitive: true},
		{Name: "list", Description: "List entities", InputSchema: map[string]any{"entity_type": "string"}, Primitive: true},
		{Name: "work_orders.CreateOrder", Description: "Create a work order", InputSchema: map[string]any{"title": "string", "description": "string"}, Namespace: "work_orders"},
		{Name: "work_orders.ListOrders", Description: "List work orders", InputSchema: map[string]any{"state": "string"}, Namespace: "work_orders"},
	}

	systemPrompt := GeneratePrompt(PromptOptions{
		Tools:     candidates,
		ToolCalls: true,
		Bindings:  true,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	openuiLang, err := client.Generate(ctx, systemPrompt, "Genera una interfaz OpenUI Lang compacta para listar órdenes de trabajo y crear una nueva.")
	if err != nil {
		t.Fatalf("LLM Generate failed: %v", err)
	}

	res := Parse(openuiLang)
	if res == nil {
		t.Fatal("Parse returned nil")
	}
	if len(res.Errors) > 0 {
		t.Fatalf("expected valid OpenUI Lang without parse errors, got %v\nraw:\n%s", res.Errors, openuiLang)
	}
	if res.Root == nil {
		t.Fatalf("expected non-nil Root element tree\nraw:\n%s", openuiLang)
	}
}
