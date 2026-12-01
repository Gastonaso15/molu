package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/Gastonaso15/molu/pkg/openui"
	"github.com/Gastonaso15/molu/pkg/taxonomy"
)

type stubMCPCaller struct {
	mu          sync.Mutex
	lastTenant  string
	lastRoles   []string
	lastTool    string
	lastArgs    map[string]any
	catalog     []openui.ToolCandidate
	catalogErr  error
	callResult  any
	callErr     error
}

func (s *stubMCPCaller) FetchCatalog(_ context.Context, tenant string, roles []string) ([]openui.ToolCandidate, error) {
	s.mu.Lock()
	s.lastTenant = tenant
	s.lastRoles = append([]string(nil), roles...)
	cat := append([]openui.ToolCandidate(nil), s.catalog...)
	err := s.catalogErr
	s.mu.Unlock()
	return cat, err
}

func (s *stubMCPCaller) CallTool(_ context.Context, tenant string, roles []string, toolName string, args map[string]any) (any, error) {
	s.mu.Lock()
	s.lastTenant = tenant
	s.lastRoles = append([]string(nil), roles...)
	s.lastTool = toolName
	s.lastArgs = args
	res := s.callResult
	err := s.callErr
	s.mu.Unlock()
	return res, err
}

type stubLLMClient struct {
	mu         sync.Mutex
	lastSystem string
	lastUser   string
	response   string
	err        error
}

func (s *stubLLMClient) Generate(_ context.Context, systemPrompt, userPrompt string) (string, error) {
	s.mu.Lock()
	s.lastSystem = systemPrompt
	s.lastUser = userPrompt
	resp := s.response
	err := s.err
	s.mu.Unlock()
	return resp, err
}

func sampleCatalog() []openui.ToolCandidate {
	schemaOrder := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"title": map[string]any{"type": "string", "description": "Order title"},
		},
		"required": []any{"title"},
	}
	return []openui.ToolCandidate{
		{Name: "walk", Description: "Execute FSM step on target object", Primitive: true},
		{Name: "find", Description: "Search substrate entities by filter", Primitive: true},
		{Name: "get", Description: "Retrieve full object detail", Primitive: true},
		{Name: "work_orders.CreateOrder", Namespace: "work_orders", Description: "Create a work order", InputSchema: schemaOrder},
		{Name: "work_orders.ListOrders", Namespace: "work_orders", Description: "List work orders", InputSchema: map[string]any{"type": "object"}},
		{Name: "work_orders.OrderMetricsReport", Namespace: "work_orders", Description: "Metrics report", InputSchema: map[string]any{"type": "object"}},
	}
}

func TestLoadConfigFromEnv(t *testing.T) {
	env := func(m map[string]string) func(string) string {
		return func(k string) string { return m[k] }
	}

	cfg := loadConfigFromEnv(env(map[string]string{}))
	if cfg.Addr != ":8095" {
		t.Fatalf("expected default addr :8095, got %q", cfg.Addr)
	}
	if cfg.MoluTransport != "http" {
		t.Fatalf("expected default transport http, got %q", cfg.MoluTransport)
	}

	cfgStdio := loadConfigFromEnv(env(map[string]string{
		"OPENUI_DEMO_ADDR":      "127.0.0.1:9095",
		"OPENUI_MOLU_TRANSPORT": "stdio",
		"OPENUI_MOLU_CMD":       "./bin/molu",
		"OPENUI_DEFAULT_TENANT": "acme",
		"OPENUI_DEFAULT_ROLES":  "operator, supervisor",
	}))
	if cfgStdio.Addr != "127.0.0.1:9095" || cfgStdio.MoluTransport != "stdio" || cfgStdio.MoluCmd != "./bin/molu" {
		t.Fatalf("unexpected stdio config: %+v", cfgStdio)
	}
	if cfgStdio.DefaultTenant != "acme" || len(cfgStdio.DefaultRoles) != 2 {
		t.Fatalf("unexpected tenant/roles defaults: %+v", cfgStdio)
	}
}

func TestDemoServer_HealthzAndIndex(t *testing.T) {
	srv := newDemoServer(demoConfig{MoluTransport: "http", MoluURL: "http://localhost:8080", DefaultTenant: "acme"}, &stubMCPCaller{}, nil, errors.New("no api key"))
	mux := srv.newMux()

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on /healthz, got %d", rec.Code)
	}
	var hz map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &hz); err != nil {
		t.Fatalf("invalid healthz JSON: %v", err)
	}
	if hz["status"] != "ok" || hz["llm_configured"] != false {
		t.Fatalf("unexpected healthz payload: %+v", hz)
	}
	if hz["default_tenant"] != "acme" {
		t.Fatalf("healthz must publish the default tenant for the UI, got %+v", hz["default_tenant"])
	}

	reqUI := httptest.NewRequest(http.MethodGet, "/", nil)
	recUI := httptest.NewRecorder()
	mux.ServeHTTP(recUI, reqUI)
	htmlBody := recUI.Body.String()
	if recUI.Code != http.StatusOK || !strings.Contains(strings.ToLower(htmlBody), "<html") {
		t.Fatalf("expected 200 HTML response on /, got %d: %s", recUI.Code, htmlBody)
	}
	if !strings.Contains(recUI.Header().Get("Content-Type"), "text/html") {
		t.Fatalf("expected text/html content-type, got %q", recUI.Header().Get("Content-Type"))
	}
	lowerHTML := strings.ToLower(htmlBody)
	for _, needle := range []string{"/api/catalog", "/api/generate", "/api/run", "tenant", "roles", "openui"} {
		if !strings.Contains(lowerHTML, needle) {
			t.Fatalf("expected embedded web UI to include %q", needle)
		}
	}
	if strings.Contains(lowerHTML, "seam") {
		t.Fatalf("domain neutrality violation: embedded HTML mentions forbidden word")
	}
	for _, ext := range []string{`src="http`, `href="http`, `src='http`, `href='http`} {
		if strings.Contains(lowerHTML, ext) {
			t.Fatalf("embedded HTML must be offline/self-contained, found external ref %q", ext)
		}
	}
}

func TestDemoServer_ParseEndpoint(t *testing.T) {
	mux := newDemoServer(demoConfig{}, &stubMCPCaller{}, nil, nil).newMux()

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/parse", strings.NewReader(`{"program":"root = Stack([Card(\"Orders\", Table([]))])"}`)))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on /api/parse, got %d: %s", rec.Code, rec.Body.String())
	}
	var out parseResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode parseResponse: %v", err)
	}
	if out.Root == nil || out.Root.Type != "Stack" {
		t.Fatalf("expected Stack root, got %+v", out.Root)
	}

	recEmpty := httptest.NewRecorder()
	mux.ServeHTTP(recEmpty, httptest.NewRequest(http.MethodPost, "/api/parse", strings.NewReader(`{"program":"  "}`)))
	if recEmpty.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on empty program, got %d", recEmpty.Code)
	}
}

func TestDemoServer_CatalogEndpoint(t *testing.T) {
	mcpStub := &stubMCPCaller{catalog: sampleCatalog()}
	srv := newDemoServer(demoConfig{}, mcpStub, &stubLLMClient{}, nil)
	mux := srv.newMux()

	req := httptest.NewRequest(http.MethodGet, "/api/catalog?tenant=t1&roles=ops,admin", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var body catalogResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode catalog response: %v", err)
	}
	if body.Tenant != "t1" || len(body.Roles) != 2 || body.Count != len(sampleCatalog()) {
		t.Fatalf("unexpected catalog response metadata: %+v", body)
	}
	if len(body.Components) != len(sampleCatalog()) {
		t.Fatalf("expected %d components, got %d", len(sampleCatalog()), len(body.Components))
	}
	if mcpStub.lastTenant != "t1" || len(mcpStub.lastRoles) != 2 {
		t.Fatalf("tenant/roles not propagated to MCPCaller: %q %v", mcpStub.lastTenant, mcpStub.lastRoles)
	}
}

func TestDemoServer_GenerateEndpoint(t *testing.T) {
	mcpStub := &stubMCPCaller{catalog: sampleCatalog()}
	llmStub := &stubLLMClient{
		response: "root = Stack([header, btn])\nheader = CardHeader(\"Orders\")\nbtn = Button(\"Create\", @Run(\"work_orders.CreateOrder\", {title: \"Fix pump\"}))",
	}
	srv := newDemoServer(demoConfig{}, mcpStub, llmStub, nil)
	mux := srv.newMux()

	payload := `{"tenant":"t2","roles":["operator"],"query":"Create an order to fix pump"}`
	req := httptest.NewRequest(http.MethodPost, "/api/generate", strings.NewReader(payload))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var resp generateResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode generateResponse: %v", err)
	}
	if resp.Root == nil || resp.Root.Type != "Stack" || len(resp.ParseErrors) != 0 {
		t.Fatalf("expected parsed Stack root without errors, got root=%+v errs=%v", resp.Root, resp.ParseErrors)
	}
	if !strings.Contains(llmStub.lastSystem, "work_orders.CreateOrder") {
		t.Fatalf("expected generated system prompt to expose admitted tool, got: %s", llmStub.lastSystem)
	}

	// Missing LLM should return 503 clearly.
	srvNoLLM := newDemoServer(demoConfig{}, mcpStub, nil, errors.New("GEMINI_API_KEY missing"))
	recNoLLM := httptest.NewRecorder()
	srvNoLLM.newMux().ServeHTTP(recNoLLM, httptest.NewRequest(http.MethodPost, "/api/generate", strings.NewReader(payload)))
	if recNoLLM.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 when LLM unconfigured, got %d", recNoLLM.Code)
	}

	// Empty query should return 400.
	recEmpty := httptest.NewRecorder()
	mux.ServeHTTP(recEmpty, httptest.NewRequest(http.MethodPost, "/api/generate", strings.NewReader(`{"tenant":"t2","query":"  "}`)))
	if recEmpty.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for empty query, got %d", recEmpty.Code)
	}
}

func TestDemoServer_RunEndpoint_SuccessAndTaxonomy(t *testing.T) {
	cases := []struct {
		name       string
		err        *taxonomy.TypedError
		wantStatus int
	}{
		{"NOT_OFFERED", taxonomy.NewNotOffered("t1", "work_orders.CreateOrder"), http.StatusForbidden},
		{"NOT_FOUND", taxonomy.NewNotFound("t1", "wo-999"), http.StatusNotFound},
		{"EMPTY", taxonomy.NewEmpty("t1", "work_orders.ListOrders", map[string]any{"status": "CLOSED"}), http.StatusOK},
		{"INVALID_TRANSITION", taxonomy.WrapXoluInvalidTransition(&taxonomy.TypedError{Code: taxonomy.PrefixXolu + string(taxonomy.CodeInvalidTransition), Message: "guard: assignee required"}), http.StatusConflict},
		{"CONTRACT_VIOLATION", taxonomy.NewContractViolation("t1", "work_orders.CreateOrder", []string{"title"}), http.StatusUnprocessableEntity},
		{"SUBSTRATE_UNAVAILABLE", taxonomy.NewSubstrateUnavailable("2026-11-30T20:00:00Z", "2026-11-30T20:00:02Z", 1, 3), http.StatusServiceUnavailable},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mcpStub := &stubMCPCaller{callErr: tc.err}
			mux := newDemoServer(demoConfig{}, mcpStub, nil, nil).newMux()

			body := `{"tenant":"t1","roles":["op"],"tool":"work_orders.CreateOrder","args":{"title":"Test"}}`
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/run", strings.NewReader(body)))

			if rec.Code != tc.wantStatus {
				t.Fatalf("expected status %d, got %d: %s", tc.wantStatus, rec.Code, rec.Body.String())
			}
			var out runResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
				t.Fatalf("decode runResponse: %v", err)
			}
			if out.OK || out.TypedError == nil || out.TypedError.Code != tc.err.Code || out.TypedError.Message != tc.err.Message {
				t.Fatalf("expected verbatim typed_error %+v, got %+v", tc.err, out)
			}
		})
	}

	// Success case
	mcpStub := &stubMCPCaller{callResult: map[string]any{"order_id": "wo-1", "state": "OPEN"}}
	mux := newDemoServer(demoConfig{}, mcpStub, nil, nil).newMux()
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/run", bytes.NewBufferString(`{"tenant":"t1","roles":["op"],"tool":"work_orders.CreateOrder","args":{"title":"Fix"}}`)))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on success, got %d: %s", rec.Code, rec.Body.String())
	}
	var out runResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode success runResponse: %v", err)
	}
	if !out.OK || mcpStub.lastTool != "work_orders.CreateOrder" {
		t.Fatalf("unexpected run success output: %+v tool=%q", out, mcpStub.lastTool)
	}
}

func TestDemoServer_ConcurrentRequests(t *testing.T) {
	mcpStub := &stubMCPCaller{
		catalog:    sampleCatalog(),
		callResult: map[string]any{"ok": true},
	}
	llmStub := &stubLLMClient{
		response: `root = CardHeader("Concurrent OK")`,
	}
	mux := newDemoServer(demoConfig{}, mcpStub, llmStub, nil).newMux()

	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r1 := httptest.NewRecorder()
			mux.ServeHTTP(r1, httptest.NewRequest(http.MethodGet, "/api/catalog?tenant=t1", nil))
			if r1.Code != http.StatusOK {
				t.Errorf("catalog status %d", r1.Code)
			}

			r2 := httptest.NewRecorder()
			mux.ServeHTTP(r2, httptest.NewRequest(http.MethodPost, "/api/generate", strings.NewReader(`{"tenant":"t1","query":"list"}`)))
			if r2.Code != http.StatusOK {
				t.Errorf("generate status %d", r2.Code)
			}

			r3 := httptest.NewRecorder()
			mux.ServeHTTP(r3, httptest.NewRequest(http.MethodPost, "/api/run", strings.NewReader(`{"tenant":"t1","tool":"find","args":{}}`)))
			if r3.Code != http.StatusOK {
				t.Errorf("run status %d", r3.Code)
			}
		}()
	}
	wg.Wait()
}
