package openui

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os/exec"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Gastonaso15/molu/pkg/taxonomy"
)

// MCPCaller abstracts communication with molu over MCP (stdio or streamable-http).
type MCPCaller interface {
	FetchCatalog(ctx context.Context, tenant string, roles []string) ([]ToolCandidate, error)
	CallTool(ctx context.Context, tenant string, roles []string, toolName string, args map[string]any) (any, error)
}

type rpcRequest struct {
	JSONRPC string `json:"jsonrpc"`
	ID      int64  `json:"id,omitempty"`
	Method  string `json:"method"`
	Params  any    `json:"params,omitempty"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      any             `json:"id"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *rpcErrorObj    `json:"error,omitempty"`
}

type rpcErrorObj struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data,omitempty"`
}

// ExecuteAction runs a parsed @Run action against molu via MCPCaller,
// preserving any typed taxonomy error returned by molu.
func ExecuteAction(ctx context.Context, caller MCPCaller, tenant string, roles []string, action ActionCall) (any, error) {
	if caller == nil {
		return nil, errors.New("mcp caller is nil")
	}
	if action.Name != "@Run" {
		return nil, fmt.Errorf("unsupported action %q for remote execution", action.Name)
	}

	toolName := strings.TrimSpace(action.Tool)
	if toolName == "" && len(action.Args) > 0 {
		if s, ok := action.Args[0].(string); ok {
			toolName = strings.TrimSpace(s)
		}
	}
	if toolName == "" {
		return nil, taxonomy.NewContractViolation(tenant, "@Run", []string{"tool"})
	}

	args := make(map[string]any)
	if len(action.Args) > 1 {
		if m, ok := action.Args[1].(map[string]any); ok {
			for k, v := range m {
				args[k] = v
			}
		}
	}
	for k, v := range action.NamedArgs {
		args[k] = v
	}

	return caller.CallTool(ctx, tenant, roles, toolName, args)
}

// HTTPMCPClient connects to molu's streamable-http transport (POST /mcp).
type HTTPMCPClient struct {
	endpoint    string
	bearerToken string
	httpClient  *http.Client

	nextID      atomic.Int64
	initMu      sync.Mutex
	initialized bool
}

// NewHTTPMCPClient creates an MCP client targeting molu's streamable-http endpoint.
func NewHTTPMCPClient(baseURL, bearerToken string, timeout time.Duration) *HTTPMCPClient {
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	endpoint := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if endpoint != "" && !strings.HasSuffix(endpoint, "/mcp") {
		endpoint += "/mcp"
	}
	return &HTTPMCPClient{
		endpoint:    endpoint,
		bearerToken: bearerToken,
		httpClient:  &http.Client{Timeout: timeout},
	}
}

func (c *HTTPMCPClient) ensureInitialized(ctx context.Context) error {
	c.initMu.Lock()
	defer c.initMu.Unlock()
	if c.initialized {
		return nil
	}
	if _, err := c.doCall(ctx, "initialize", map[string]any{"protocolVersion": "2024-11-05"}); err != nil {
		return err
	}
	_ = c.sendNotify(ctx, "notifications/initialized")
	c.initialized = true
	return nil
}

// FetchCatalog calls tools/list and converts the response into []ToolCandidate.
func (c *HTTPMCPClient) FetchCatalog(ctx context.Context, tenant string, roles []string) ([]ToolCandidate, error) {
	if err := c.ensureInitialized(ctx); err != nil {
		return nil, err
	}
	resp, err := c.doCall(ctx, "tools/list", listRequestParams(tenant, roles))
	if err != nil {
		return nil, err
	}
	return decodeListResult(resp)
}

// CallTool calls tools/call and returns the parsed JSON result or typed taxonomy error.
func (c *HTTPMCPClient) CallTool(ctx context.Context, tenant string, roles []string, toolName string, args map[string]any) (any, error) {
	if err := c.ensureInitialized(ctx); err != nil {
		return nil, err
	}
	resp, err := c.doCall(ctx, "tools/call", callRequestParams(tenant, roles, toolName, args))
	if err != nil {
		return nil, err
	}
	return decodeCallResult(resp)
}

func (c *HTTPMCPClient) sendNotify(ctx context.Context, method string) error {
	payload, _ := json.Marshal(rpcRequest{JSONRPC: "2.0", Method: method})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if c.bearerToken != "" {
		req.Header.Set("Authorization", "Bearer "+c.bearerToken)
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	_ = resp.Body.Close()
	return nil
}

func (c *HTTPMCPClient) doCall(ctx context.Context, method string, params any) (*rpcResponse, error) {
	reqBody, err := json.Marshal(rpcRequest{
		JSONRPC: "2.0",
		ID:      c.nextID.Add(1),
		Method:  method,
		Params:  params,
	})
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(reqBody))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	if c.bearerToken != "" {
		req.Header.Set("Authorization", "Bearer "+c.bearerToken)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("mcp http error (%d): %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}

	jsonBytes := raw
	if strings.Contains(resp.Header.Get("Content-Type"), "text/event-stream") {
		jsonBytes = extractSSEData(raw)
	}
	var out rpcResponse
	if err := json.Unmarshal(jsonBytes, &out); err != nil {
		return nil, fmt.Errorf("decode mcp response: %w", err)
	}
	return &out, nil
}

func extractSSEData(raw []byte) []byte {
	scanner := bufio.NewScanner(bytes.NewReader(raw))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "data:") {
			return []byte(strings.TrimSpace(strings.TrimPrefix(line, "data:")))
		}
	}
	return raw
}

// StdioMCPClient communicates with a molu server over newline-delimited JSON-RPC stdio.
type StdioMCPClient struct {
	mu          sync.Mutex
	cmd         *exec.Cmd
	in          *bufio.Scanner
	out         io.WriteCloser
	closer      io.Closer
	nextID      int64
	initialized bool
}

// NewPipeMCPClient wraps an existing reader/writer pair (e.g. io.Pipe) for MCP stdio.
func NewPipeMCPClient(r io.Reader, w io.WriteCloser) *StdioMCPClient {
	scanner := bufio.NewScanner(r)
	buf := make([]byte, 64*1024)
	scanner.Buffer(buf, 4*1024*1024)
	return &StdioMCPClient{
		in:  scanner,
		out: w,
	}
}

// StartStdioMCPClient launches a molu subprocess and connects over its stdin/stdout.
func StartStdioMCPClient(ctx context.Context, binPath string, args []string, env []string) (*StdioMCPClient, error) {
	cmd := exec.CommandContext(ctx, binPath, args...)
	if len(env) > 0 {
		cmd.Env = env
	}
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		_ = stdin.Close()
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		_ = stdin.Close()
		return nil, err
	}
	client := NewPipeMCPClient(stdout, stdin)
	client.cmd = cmd
	client.closer = stdout
	return client, nil
}

// Close closes the stdio writer and waits for any subprocess to exit.
func (c *StdioMCPClient) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	var err error
	if c.out != nil {
		err = c.out.Close()
	}
	if c.closer != nil {
		_ = c.closer.Close()
	}
	if c.cmd != nil && c.cmd.Process != nil {
		_ = c.cmd.Wait()
	}
	return err
}

func (c *StdioMCPClient) ensureInitializedLocked() error {
	if c.initialized {
		return nil
	}
	if _, err := c.roundTripLocked("initialize", map[string]any{"protocolVersion": "2024-11-05"}); err != nil {
		return err
	}
	notif, _ := json.Marshal(rpcRequest{JSONRPC: "2.0", Method: "notifications/initialized"})
	if _, err := c.out.Write(append(notif, '\n')); err != nil {
		return err
	}
	c.initialized = true
	return nil
}

// FetchCatalog calls tools/list over stdio.
func (c *StdioMCPClient) FetchCatalog(ctx context.Context, tenant string, roles []string) ([]ToolCandidate, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.ensureInitializedLocked(); err != nil {
		return nil, err
	}
	resp, err := c.roundTripLocked("tools/list", listRequestParams(tenant, roles))
	if err != nil {
		return nil, err
	}
	return decodeListResult(resp)
}

// CallTool calls tools/call over stdio.
func (c *StdioMCPClient) CallTool(ctx context.Context, tenant string, roles []string, toolName string, args map[string]any) (any, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.ensureInitializedLocked(); err != nil {
		return nil, err
	}
	resp, err := c.roundTripLocked("tools/call", callRequestParams(tenant, roles, toolName, args))
	if err != nil {
		return nil, err
	}
	return decodeCallResult(resp)
}

func (c *StdioMCPClient) roundTripLocked(method string, params any) (*rpcResponse, error) {
	c.nextID++
	reqBytes, err := json.Marshal(rpcRequest{
		JSONRPC: "2.0",
		ID:      c.nextID,
		Method:  method,
		Params:  params,
	})
	if err != nil {
		return nil, err
	}
	if _, err := c.out.Write(append(reqBytes, '\n')); err != nil {
		return nil, err
	}
	for c.in.Scan() {
		line := bytes.TrimSpace(c.in.Bytes())
		if len(line) == 0 {
			continue
		}
		var msg rpcResponse
		if err := json.Unmarshal(line, &msg); err != nil {
			return nil, fmt.Errorf("decode stdio response: %w", err)
		}
		// Skip server-initiated notifications (no id).
		if msg.ID == nil {
			continue
		}
		return &msg, nil
	}
	if err := c.in.Err(); err != nil {
		return nil, err
	}
	return nil, io.EOF
}

func listRequestParams(tenant string, roles []string) map[string]any {
	params := map[string]any{"tenant": tenant}
	if len(roles) > 0 {
		params["roles"] = roles
	}
	return params
}

func callRequestParams(tenant string, roles []string, toolName string, args map[string]any) map[string]any {
	if args == nil {
		args = map[string]any{}
	}
	params := map[string]any{
		"name":      toolName,
		"arguments": args,
	}
	if tenant != "" {
		params["tenant"] = tenant
	}
	if len(roles) > 0 {
		params["roles"] = roles
	}
	return params
}

func decodeListResult(resp *rpcResponse) ([]ToolCandidate, error) {
	if resp.Error != nil {
		return nil, extractTypedRPCError(resp.Error)
	}
	var res struct {
		Tools []struct {
			Name        string         `json:"name"`
			Description string         `json:"description"`
			InputSchema map[string]any `json:"inputSchema"`
		} `json:"tools"`
	}
	if err := json.Unmarshal(resp.Result, &res); err != nil {
		return nil, fmt.Errorf("decode tools/list result: %w", err)
	}
	out := make([]ToolCandidate, 0, len(res.Tools))
	for _, t := range res.Tools {
		ns := ""
		prim := true
		if idx := strings.IndexByte(t.Name, '.'); idx > 0 {
			ns = t.Name[:idx]
			prim = false
		}
		out = append(out, ToolCandidate{
			Name:        t.Name,
			Description: t.Description,
			InputSchema: t.InputSchema,
			Namespace:   ns,
			Primitive:   prim,
		})
	}
	return out, nil
}

func decodeCallResult(resp *rpcResponse) (any, error) {
	if resp.Error != nil {
		return nil, extractTypedRPCError(resp.Error)
	}
	var res struct {
		IsError bool `json:"isError"`
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
	}
	if err := json.Unmarshal(resp.Result, &res); err != nil {
		return nil, fmt.Errorf("decode tools/call result: %w", err)
	}
	var text string
	if len(res.Content) > 0 {
		text = res.Content[0].Text
	}
	if res.IsError {
		var te taxonomy.TypedError
		if err := json.Unmarshal([]byte(text), &te); err == nil && te.Code != "" {
			return nil, &te
		}
		return nil, errors.New(text)
	}
	var parsed any
	if err := json.Unmarshal([]byte(text), &parsed); err == nil {
		return parsed, nil
	}
	return text, nil
}

func extractTypedRPCError(rpcErr *rpcErrorObj) error {
	if len(rpcErr.Data) > 0 {
		var te taxonomy.TypedError
		if err := json.Unmarshal(rpcErr.Data, &te); err == nil && te.Code != "" {
			return &te
		}
	}
	return fmt.Errorf("mcp error (%d): %s", rpcErr.Code, rpcErr.Message)
}
