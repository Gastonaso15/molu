package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/Gastonaso15/molu/pkg/openui"
	"github.com/Gastonaso15/molu/pkg/taxonomy"
)

type demoConfig struct {
	Addr            string
	MoluTransport   string
	MoluURL         string
	MoluBearerToken string
	MoluCmd         string
	DefaultTenant   string
	DefaultRoles    []string
}

func loadConfigFromEnv(getenv func(string) string) demoConfig {
	addr := strings.TrimSpace(getenv("OPENUI_DEMO_ADDR"))
	if addr == "" {
		addr = ":8095"
	}

	transport := strings.ToLower(strings.TrimSpace(getenv("OPENUI_MOLU_TRANSPORT")))
	moluURL := strings.TrimSpace(getenv("OPENUI_MOLU_URL"))
	moluCmd := strings.TrimSpace(getenv("OPENUI_MOLU_CMD"))
	if transport == "" {
		if moluCmd != "" && moluURL == "" {
			transport = "stdio"
		} else {
			transport = "http"
		}
	}
	if moluURL == "" {
		moluURL = "http://localhost:8080"
	}
	if moluCmd == "" {
		moluCmd = "./bin/molu"
	}

	tenant := strings.TrimSpace(getenv("OPENUI_DEFAULT_TENANT"))
	if tenant == "" {
		tenant = "demo"
	}

	return demoConfig{
		Addr:            addr,
		MoluTransport:   transport,
		MoluURL:         moluURL,
		MoluBearerToken: strings.TrimSpace(getenv("OPENUI_MOLU_TOKEN")),
		MoluCmd:         moluCmd,
		DefaultTenant:   tenant,
		DefaultRoles:    splitRoles(getenv("OPENUI_DEFAULT_ROLES")),
	}
}

func splitRoles(raw string) []string {
	var out []string
	for _, part := range strings.Split(raw, ",") {
		if role := strings.TrimSpace(part); role != "" {
			out = append(out, role)
		}
	}
	return out
}

type catalogComponent struct {
	Name        string         `json:"Name"`
	ToolName    string         `json:"ToolName"`
	Type        string         `json:"Type"`
	Props       map[string]any `json:"Props,omitempty"`
	Actions     []string       `json:"Actions,omitempty"`
	Description string         `json:"Description,omitempty"`
}

type catalogResponse struct {
	Tenant           string                 `json:"tenant"`
	Roles            []string               `json:"roles"`
	Count            int                    `json:"count"`
	Tools            []openui.ToolCandidate `json:"tools"`
	Components       []catalogComponent     `json:"components"`
	PromptPreview    string                 `json:"prompt_preview"`
	CatalogJSONBytes int                    `json:"catalog_json_bytes"`
	PromptBytes      int                    `json:"prompt_bytes"`
	CompressionRatio float64                `json:"compression_ratio"`
}

type parseRequest struct {
	Program string `json:"program"`
}

type parseResponse struct {
	Program      string              `json:"program"`
	Root         *openui.ElementNode `json:"root,omitempty"`
	InitialState map[string]any      `json:"initial_state,omitempty"`
	ParseErrors  []string            `json:"parse_errors,omitempty"`
}

type generateRequest struct {
	Tenant    string   `json:"tenant"`
	Roles     []string `json:"roles"`
	Query     string   `json:"query"`
	ToolCalls *bool    `json:"tool_calls,omitempty"`
}

type generateResponse struct {
	Tenant           string              `json:"tenant"`
	Roles            []string            `json:"roles"`
	Prompt           string              `json:"prompt"`
	Program          string              `json:"program"`
	Root             *openui.ElementNode `json:"root,omitempty"`
	InitialState     map[string]any      `json:"initial_state,omitempty"`
	ParseErrors      []string            `json:"parse_errors,omitempty"`
	ToolsCount       int                 `json:"tools_count"`
	CatalogJSONBytes int                 `json:"catalog_json_bytes"`
	PromptBytes      int                 `json:"prompt_bytes"`
}

type runRequest struct {
	Tenant string         `json:"tenant"`
	Roles  []string       `json:"roles"`
	Tool   string         `json:"tool"`
	Args   map[string]any `json:"args,omitempty"`
}

type runResponse struct {
	OK         bool                 `json:"ok"`
	Tool       string               `json:"tool"`
	Result     any                  `json:"result,omitempty"`
	TypedError *taxonomy.TypedError `json:"typed_error,omitempty"`
	Error      string               `json:"error,omitempty"`
}

type apiErrorResponse struct {
	Code       string               `json:"code"`
	Error      string               `json:"error"`
	TypedError *taxonomy.TypedError `json:"typed_error,omitempty"`
}

type demoServer struct {
	cfg       demoConfig
	mcp       openui.MCPCaller
	llm       openui.LLMClient
	llmErr    error
	uiHandler http.Handler
}

//go:embed web/index.html
var embeddedIndexHTML string

func newDemoServer(cfg demoConfig, mcp openui.MCPCaller, llm openui.LLMClient, llmErr error) *demoServer {
	return &demoServer{
		cfg:    cfg,
		mcp:    mcp,
		llm:    llm,
		llmErr: llmErr,
		uiHandler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/" {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = io.WriteString(w, embeddedIndexHTML)
		}),
	}
}

func (s *demoServer) newMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.handleHealthz)
	mux.HandleFunc("GET /api/catalog", s.handleCatalog)
	mux.HandleFunc("POST /api/generate", s.handleGenerate)
	mux.HandleFunc("POST /api/parse", s.handleParse)
	mux.HandleFunc("POST /api/run", s.handleRun)
	mux.Handle("/", s.uiHandler)
	return mux
}

func (s *demoServer) resolveTenantRoles(tenant string, roles []string) (string, []string) {
	t := strings.TrimSpace(tenant)
	if t == "" {
		t = s.cfg.DefaultTenant
	}
	if len(roles) == 0 && len(s.cfg.DefaultRoles) > 0 {
		roles = append([]string(nil), s.cfg.DefaultRoles...)
	}
	return t, roles
}

func (s *demoServer) handleHealthz(w http.ResponseWriter, _ *http.Request) {
	payload := map[string]any{
		"status":         "ok",
		"transport":      s.cfg.MoluTransport,
		"llm_configured": s.llm != nil,
		"default_tenant": s.cfg.DefaultTenant,
		"default_roles":  s.cfg.DefaultRoles,
	}
	if s.llmErr != nil {
		payload["llm_error"] = s.llmErr.Error()
	}
	writeJSON(w, http.StatusOK, payload)
}

func (s *demoServer) handleCatalog(w http.ResponseWriter, r *http.Request) {
	tenant, roles := s.resolveTenantRoles(r.URL.Query().Get("tenant"), splitRoles(r.URL.Query().Get("roles")))
	tools, err := s.mcp.FetchCatalog(r.Context(), tenant, roles)
	if err != nil {
		writeUpstreamError(w, err)
		return
	}

	lib := openui.MapCatalogToLibrary(tools)
	prompt := openui.GeneratePrompt(openui.PromptOptions{
		Tools:     tools,
		ToolCalls: true,
		Bindings:  true,
	})
	rawCatalog, _ := json.Marshal(tools)
	ratio := 0.0
	if len(rawCatalog) > 0 {
		ratio = float64(len(prompt)) / float64(len(rawCatalog))
	}

	components := make([]catalogComponent, len(lib.Components))
	for i, c := range lib.Components {
		components[i] = catalogComponent{
			Name:        c.Name,
			ToolName:    c.ToolName,
			Type:        c.Type.String(),
			Props:       c.Props,
			Actions:     c.Actions,
			Description: c.Description,
		}
	}

	writeJSON(w, http.StatusOK, catalogResponse{
		Tenant:           tenant,
		Roles:            roles,
		Count:            len(tools),
		Tools:            tools,
		Components:       components,
		PromptPreview:    prompt,
		CatalogJSONBytes: len(rawCatalog),
		PromptBytes:      len(prompt),
		CompressionRatio: ratio,
	})
}

func (s *demoServer) handleParse(w http.ResponseWriter, r *http.Request) {
	var req parseRequest
	if err := decodeJSONBody(r.Body, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, apiErrorResponse{Code: "BAD_REQUEST", Error: err.Error()})
		return
	}
	if strings.TrimSpace(req.Program) == "" {
		writeJSON(w, http.StatusBadRequest, apiErrorResponse{Code: "BAD_REQUEST", Error: "program is required"})
		return
	}
	res := openui.Parse(req.Program)
	writeJSON(w, http.StatusOK, parseResponse{
		Program:      req.Program,
		Root:         res.Root,
		InitialState: extractInitialState(res.Meta),
		ParseErrors:  res.Errors,
	})
}

func extractInitialState(meta map[string]any) map[string]any {
	raw, ok := meta["state"].(map[string]any)
	if !ok || len(raw) == 0 {
		return nil
	}
	out := make(map[string]any)
	for k, v := range raw {
		if strings.HasPrefix(k, "$") {
			clean := strings.TrimPrefix(k, "$")
			if _, exists := out[clean]; !exists {
				out[clean] = v
			}
			continue
		}
		out[k] = v
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func (s *demoServer) handleGenerate(w http.ResponseWriter, r *http.Request) {
	var req generateRequest
	if err := decodeJSONBody(r.Body, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, apiErrorResponse{Code: "BAD_REQUEST", Error: err.Error()})
		return
	}
	if strings.TrimSpace(req.Query) == "" {
		writeJSON(w, http.StatusBadRequest, apiErrorResponse{Code: "BAD_REQUEST", Error: "query is required"})
		return
	}
	if s.llm == nil {
		msg := "LLM provider is not configured"
		if s.llmErr != nil {
			msg = s.llmErr.Error()
		}
		writeJSON(w, http.StatusServiceUnavailable, apiErrorResponse{Code: "LLM_NOT_CONFIGURED", Error: msg})
		return
	}

	tenant, roles := s.resolveTenantRoles(req.Tenant, req.Roles)
	tools, err := s.mcp.FetchCatalog(r.Context(), tenant, roles)
	if err != nil {
		writeUpstreamError(w, err)
		return
	}

	toolCalls := true
	if req.ToolCalls != nil {
		toolCalls = *req.ToolCalls
	}
	sysPrompt := openui.GeneratePrompt(openui.PromptOptions{
		Tools:     tools,
		ToolCalls: toolCalls,
		Bindings:  true,
	})
	program, err := s.llm.Generate(r.Context(), sysPrompt, req.Query)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, apiErrorResponse{Code: "LLM_ERROR", Error: err.Error()})
		return
	}

	res := openui.Parse(program)
	rawCatalog, _ := json.Marshal(tools)

	writeJSON(w, http.StatusOK, generateResponse{
		Tenant:           tenant,
		Roles:            roles,
		Prompt:           sysPrompt,
		Program:          program,
		Root:             res.Root,
		InitialState:     extractInitialState(res.Meta),
		ParseErrors:      res.Errors,
		ToolsCount:       len(tools),
		CatalogJSONBytes: len(rawCatalog),
		PromptBytes:      len(sysPrompt),
	})
}

func (s *demoServer) handleRun(w http.ResponseWriter, r *http.Request) {
	var req runRequest
	if err := decodeJSONBody(r.Body, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, apiErrorResponse{Code: "BAD_REQUEST", Error: err.Error()})
		return
	}
	if strings.TrimSpace(req.Tool) == "" {
		writeJSON(w, http.StatusBadRequest, apiErrorResponse{Code: "BAD_REQUEST", Error: "tool is required"})
		return
	}

	tenant, roles := s.resolveTenantRoles(req.Tenant, req.Roles)
	action := openui.ActionCall{
		Name:      "@Run",
		Tool:      req.Tool,
		NamedArgs: req.Args,
	}
	result, err := openui.ExecuteAction(r.Context(), s.mcp, tenant, roles, action)
	if err != nil {
		var typed *taxonomy.TypedError
		if errors.As(err, &typed) {
			writeJSON(w, statusForTypedError(typed), runResponse{
				OK:         false,
				Tool:       req.Tool,
				TypedError: typed,
				Error:      typed.Error(),
			})
			return
		}
		writeJSON(w, http.StatusBadGateway, runResponse{
			OK:    false,
			Tool:  req.Tool,
			Error: err.Error(),
		})
		return
	}

	writeJSON(w, http.StatusOK, runResponse{
		OK:     true,
		Tool:   req.Tool,
		Result: result,
	})
}

func decodeJSONBody(body io.Reader, dst any) error {
	dec := json.NewDecoder(io.LimitReader(body, 1<<20))
	if err := dec.Decode(dst); err != nil {
		return fmt.Errorf("invalid JSON payload: %w", err)
	}
	return nil
}

func writeUpstreamError(w http.ResponseWriter, err error) {
	var typed *taxonomy.TypedError
	if errors.As(err, &typed) {
		writeJSON(w, statusForTypedError(typed), apiErrorResponse{
			Code:       typed.Code,
			Error:      typed.Error(),
			TypedError: typed,
		})
		return
	}
	writeJSON(w, http.StatusBadGateway, apiErrorResponse{
		Code:  "MCP_ERROR",
		Error: err.Error(),
	})
}

func statusForTypedError(typed *taxonomy.TypedError) int {
	if typed == nil {
		return http.StatusInternalServerError
	}
	switch {
	case strings.HasSuffix(typed.Code, string(taxonomy.CodeNotOffered)):
		return http.StatusForbidden
	case strings.HasSuffix(typed.Code, string(taxonomy.CodeNotFound)):
		return http.StatusNotFound
	case strings.HasSuffix(typed.Code, string(taxonomy.CodeEmpty)):
		return http.StatusOK
	case strings.HasSuffix(typed.Code, string(taxonomy.CodeInvalidTransition)):
		return http.StatusConflict
	case strings.HasSuffix(typed.Code, string(taxonomy.CodeContractViolation)):
		return http.StatusUnprocessableEntity
	case strings.HasSuffix(typed.Code, string(taxonomy.CodeSubstrateUnavailable)):
		return http.StatusServiceUnavailable
	default:
		return http.StatusBadGateway
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func buildMCPCaller(ctx context.Context, cfg demoConfig) (openui.MCPCaller, func() error, error) {
	if cfg.MoluTransport == "stdio" {
		parts := strings.Fields(cfg.MoluCmd)
		if len(parts) == 0 {
			return nil, nil, errors.New("OPENUI_MOLU_CMD is empty for stdio transport")
		}
		client, err := openui.StartStdioMCPClient(ctx, parts[0], parts[1:], os.Environ())
		if err != nil {
			return nil, nil, err
		}
		return client, client.Close, nil
	}
	return openui.NewHTTPMCPClient(cfg.MoluURL, cfg.MoluBearerToken, 30*time.Second), func() error { return nil }, nil
}

func main() {
	cfg := loadConfigFromEnv(os.Getenv)
	rootCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	mcpCaller, closeMCP, err := buildMCPCaller(rootCtx, cfg)
	if err != nil {
		log.Fatalf("failed to initialize molu MCP client (%s): %v", cfg.MoluTransport, err)
	}
	defer func() { _ = closeMCP() }()

	llmClient, llmErr := openui.NewLLMClientFromEnv(os.Getenv)
	srv := newDemoServer(cfg, mcpCaller, llmClient, llmErr)

	httpSrv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           srv.newMux(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		<-rootCtx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = httpSrv.Shutdown(shutdownCtx)
	}()

	log.Printf("openui-demo listening on %s (molu transport=%s)", cfg.Addr, cfg.MoluTransport)
	if err := httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("http server failed: %v", err)
	}
}
