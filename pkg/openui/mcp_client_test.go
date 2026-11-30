package openui

import (
	"context"
	"errors"
	"io"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/Gastonaso15/molu/pkg/hub"
	"github.com/Gastonaso15/molu/pkg/mcp"
	"github.com/Gastonaso15/molu/pkg/rpi"
	"github.com/Gastonaso15/molu/pkg/rpi/providers"
	"github.com/Gastonaso15/molu/pkg/taxonomy"
)

type stubDomainExec struct {
	fn func(ctx context.Context, toolName string, args map[string]any, actx rpi.AdmitContext) (any, error)
}

func (s *stubDomainExec) Execute(ctx context.Context, toolName string, args map[string]any, actx rpi.AdmitContext) (any, error) {
	return s.fn(ctx, toolName, args, actx)
}

type stubSubstrateExec struct {
	fn func(ctx context.Context, primitive string, args map[string]interface{}) (map[string]interface{}, error)
}

func (s *stubSubstrateExec) Execute(ctx context.Context, primitive string, args map[string]interface{}) (map[string]interface{}, error) {
	return s.fn(ctx, primitive, args)
}

type stubHealth struct {
	err error
}

func (s *stubHealth) Check() error { return s.err }

func newTestMCPServer(t *testing.T, health *stubHealth, subExec *stubSubstrateExec, domExec *stubDomainExec) *mcp.Server {
	t.Helper()
	reg := hub.NewRegistry()
	if err := reg.Register(hub.ToolRegistration{
		PublisherID: "pub-orders",
		Name:        "work_orders.CreateOrder",
		Namespace:   "work_orders",
		Description: "Create a work order",
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"title": map[string]any{"type": "string"},
			},
			"required": []any{"title"},
		},
		Metadata: map[string]any{"endpoint": "http://127.0.0.1:1/create"},
	}); err != nil {
		t.Fatalf("reg.Register: %v", err)
	}
	disc := hub.NewDiscovery(reg, providers.NewAdmitAllProvider())
	return mcp.NewServer(mcp.ServerConfig{
		Health:         health,
		Executor:       subExec,
		Discovery:      disc,
		CatalogLookup:  reg,
		DomainExecutor: domExec,
	})
}

func TestHTTPMCPClient_ListAndCall_AllTaxonomyCodes(t *testing.T) {
	health := &stubHealth{}
	subExec := &stubSubstrateExec{
		fn: func(_ context.Context, primitive string, args map[string]interface{}) (map[string]interface{}, error) {
			switch primitive {
			case "get":
				return nil, taxonomy.NewNotFound("acme", "obj-404")
			case "list":
				return map[string]interface{}{"data": []interface{}{}}, nil
			case "walk":
				return nil, &taxonomy.TypedError{
					Code:    taxonomy.PrefixXolu + string(taxonomy.CodeInvalidTransition),
					Message: "guard rejected: missing signature",
				}
			default:
				return map[string]interface{}{"ok": true, "primitive": primitive}, nil
			}
		},
	}
	domExec := &stubDomainExec{
		fn: func(_ context.Context, toolName string, args map[string]any, actx rpi.AdmitContext) (any, error) {
			return map[string]any{"id": "wo-42", "title": args["title"], "tenant": actx.Tenant}, nil
		},
	}

	srv := newTestMCPServer(t, health, subExec, domExec)
	handler, err := mcp.NewHTTPHandler(srv, mcp.HTTPConfig{Auth: "bearer", BearerToken: "secret-tok"})
	if err != nil {
		t.Fatalf("NewHTTPHandler: %v", err)
	}
	defer handler.Close()

	ts := httptest.NewServer(handler)
	defer ts.Close()

	client := NewHTTPMCPClient(ts.URL, "secret-tok", 2*time.Second)
	ctx := context.Background()

	// 1. tools/list returns 13 primitives + domain tool
	tools, err := client.FetchCatalog(ctx, "acme", []string{"tech"})
	if err != nil {
		t.Fatalf("FetchCatalog: %v", err)
	}
	if len(tools) != 14 {
		t.Fatalf("expected 14 tools (13 primitives + 1 domain), got %d", len(tools))
	}
	var foundDomain bool
	for _, tc := range tools {
		if tc.Name == "work_orders.CreateOrder" && !tc.Primitive && tc.Namespace == "work_orders" {
			foundDomain = true
		}
	}
	if !foundDomain {
		t.Fatalf("expected domain tool work_orders.CreateOrder in catalog, got %+v", tools)
	}

	// 2. tools/list without tenant preserves CONTRACT_VIOLATION from error.data
	_, err = client.FetchCatalog(ctx, "", nil)
	var te *taxonomy.TypedError
	if !errors.As(err, &te) || te.Code != taxonomy.PrefixMolu+string(taxonomy.CodeContractViolation) {
		t.Fatalf("expected CONTRACT_VIOLATION on empty tenant, got %T: %v", err, err)
	}

	// 3. ExecuteAction runs @Run("work_orders.CreateOrder", title: "Bomba")
	res, err := ExecuteAction(ctx, client, "acme", []string{"tech"}, ActionCall{
		Name:      "@Run",
		Tool:      "work_orders.CreateOrder",
		NamedArgs: map[string]any{"title": "Bomba"},
	})
	if err != nil {
		t.Fatalf("ExecuteAction: %v", err)
	}
	resMap, ok := res.(map[string]any)
	if !ok || resMap["id"] != "wo-42" || resMap["tenant"] != "acme" {
		t.Fatalf("unexpected ExecuteAction result: %#v", res)
	}

	// 4. All 6 taxonomy codes (§2.4) preserved as *taxonomy.TypedError
	cases := []struct {
		name     string
		tool     string
		args     map[string]any
		setup    func()
		wantCode string
	}{
		{
			name:     "NOT_OFFERED",
			tool:     "work_orders.HiddenTool",
			args:     map[string]any{},
			wantCode: taxonomy.PrefixMolu + string(taxonomy.CodeNotOffered),
		},
		{
			name:     "NOT_FOUND",
			tool:     "get",
			args:     map[string]any{"entity_type": "assets", "id": "obj-404"},
			wantCode: taxonomy.PrefixMolu + string(taxonomy.CodeNotFound),
		},
		{
			name:     "EMPTY",
			tool:     "list",
			args:     map[string]any{"entity_type": "assets"},
			wantCode: taxonomy.PrefixMolu + string(taxonomy.CodeEmpty),
		},
		{
			name:     "INVALID_TRANSITION",
			tool:     "walk",
			args:     map[string]any{"machine_id": "1", "input": "complete"},
			wantCode: taxonomy.PrefixXolu + string(taxonomy.CodeInvalidTransition),
		},
		{
			name:     "CONTRACT_VIOLATION",
			tool:     "get",
			args:     map[string]any{"entity_type": "assets"},
			wantCode: taxonomy.PrefixMolu + string(taxonomy.CodeContractViolation),
		},
		{
			name: "SUBSTRATE_UNAVAILABLE",
			tool: "describe",
			args: map[string]any{},
			setup: func() {
				health.err = taxonomy.NewSubstrateUnavailable("t0", "t1", 1, 3)
			},
			wantCode: taxonomy.PrefixMolu + string(taxonomy.CodeSubstrateUnavailable),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			health.err = nil
			if tc.setup != nil {
				tc.setup()
			}
			_, callErr := client.CallTool(ctx, "acme", []string{"tech"}, tc.tool, tc.args)
			var typed *taxonomy.TypedError
			if !errors.As(callErr, &typed) {
				t.Fatalf("expected *taxonomy.TypedError, got %T: %v", callErr, callErr)
			}
			if typed.Code != tc.wantCode {
				t.Fatalf("got code %q, want %q (msg=%q)", typed.Code, tc.wantCode, typed.Message)
			}
		})
	}
}

func TestHTTPMCPClient_Unauthorized(t *testing.T) {
	srv := newTestMCPServer(t, &stubHealth{}, &stubSubstrateExec{}, &stubDomainExec{})
	handler, err := mcp.NewHTTPHandler(srv, mcp.HTTPConfig{Auth: "bearer", BearerToken: "right-token"})
	if err != nil {
		t.Fatalf("NewHTTPHandler: %v", err)
	}
	defer handler.Close()
	ts := httptest.NewServer(handler)
	defer ts.Close()

	client := NewHTTPMCPClient(ts.URL, "wrong-token", 2*time.Second)
	if _, err := client.FetchCatalog(context.Background(), "acme", nil); err == nil {
		t.Fatal("expected error for unauthorized bearer token")
	}
}

func TestPipeMCPClient_Stdio_ListCallAndConcurrent(t *testing.T) {
	srv := newTestMCPServer(t, &stubHealth{}, &stubSubstrateExec{
		fn: func(_ context.Context, primitive string, args map[string]interface{}) (map[string]interface{}, error) {
			return map[string]interface{}{"primitive": primitive, "scope": args["scope"]}, nil
		},
	}, &stubDomainExec{
		fn: func(_ context.Context, toolName string, args map[string]any, _ rpi.AdmitContext) (any, error) {
			return map[string]any{"created": args["title"]}, nil
		},
	})

	clientIn, serverOut := io.Pipe()
	serverIn, clientOut := io.Pipe()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		_ = srv.Serve(ctx, serverIn, serverOut)
	}()

	client := NewPipeMCPClient(clientIn, clientOut)
	defer client.Close()

	tools, err := client.FetchCatalog(ctx, "acme", []string{"admin"})
	if err != nil || len(tools) != 14 {
		t.Fatalf("FetchCatalog stdio: tools=%d err=%v", len(tools), err)
	}

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			res, callErr := client.CallTool(ctx, "acme", nil, "describe", map[string]any{"scope": "entities"})
			if callErr != nil {
				t.Errorf("concurrent CallTool: %v", callErr)
				return
			}
			m, ok := res.(map[string]any)
			if !ok || m["primitive"] != "describe" {
				t.Errorf("unexpected result: %#v", res)
			}
		}()
	}
	wg.Wait()
}
