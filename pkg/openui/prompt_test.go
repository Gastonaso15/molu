package openui

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func sampleCatalog() []ToolCandidate {
	return []ToolCandidate{
		{Name: "walk", Description: "Walk a state machine", InputSchema: map[string]any{"machine_id": "integer"}, Primitive: true},
		{Name: "list", Description: "List entities", InputSchema: map[string]any{"entity_type": "string"}, Primitive: true},
		{Name: "orders.CreateOrder", Description: "Create a work order", InputSchema: map[string]any{"title": "string"}, Namespace: "orders"},
		{Name: "inventory.ReserveStock", Description: "Reserve stock items", InputSchema: map[string]any{"item": "string", "quantity": "integer"}, Namespace: "inventory"},
	}
}

func TestGeneratePrompt_ContainsCatalogAndInstructions(t *testing.T) {
	p := GeneratePrompt(PromptOptions{Tools: sampleCatalog(), ToolCalls: true, Bindings: true, Preamble: "PREAMBULO-DE-PRUEBA"})
	if !strings.HasPrefix(p, "PREAMBULO-DE-PRUEBA") {
		t.Error("el preámbulo va primero")
	}
	for _, want := range []string{
		"## Component Library ##", "-- Components --", "-- Output Format --", "-- Final Instruction --",
		"root = ", "@Run", "@Set", "@Reset", "-- Reactive Variables --",
		"Walk a state machine", "Create a work order", "Reserve stock items", // descripciones de las herramientas
		"Puedes usar @Run", "$variables are reactive", // opciones ToolCalls y Bindings
	} {
		if !strings.Contains(p, want) {
			t.Errorf("falta %q en el prompt", want)
		}
	}
}

func TestGeneratePrompt_OptionsToggleSections(t *testing.T) {
	p := GeneratePrompt(PromptOptions{Tools: sampleCatalog()})
	for _, absent := range []string{"Puedes usar @Run", "$variables are reactive"} {
		if strings.Contains(p, absent) {
			t.Errorf("sin la opción correspondiente no debe aparecer %q", absent)
		}
	}
}

func TestGeneratePrompt_EmptyCatalogStillYieldsAValidPrompt(t *testing.T) {
	p := GeneratePrompt(PromptOptions{})
	for _, want := range []string{"## Component Library ##", "-- Final Instruction --", "root"} {
		if !strings.Contains(p, want) {
			t.Errorf("catálogo vacío: falta %q", want)
		}
	}
}

// RF-6: neutralidad de dominio. Ni el prompt ni la librería mencionan el producto.
func TestGeneratePrompt_IsDomainNeutral(t *testing.T) {
	p := strings.ToLower(GeneratePrompt(PromptOptions{Tools: sampleCatalog(), ToolCalls: true, Bindings: true}))
	if strings.Contains(p, "seam") {
		t.Error("RF-6: el prompt menciona el producto")
	}
}

func TestMapCatalogToLibrary_SortedAndComplete(t *testing.T) {
	cl := MapCatalogToLibrary(sampleCatalog())
	if len(cl.Components) != 4 || cl.Root != "root" {
		t.Fatalf("components=%d root=%q", len(cl.Components), cl.Root)
	}
	for i := 1; i < len(cl.Components); i++ {
		if cl.Components[i-1].Name > cl.Components[i].Name {
			t.Errorf("los componentes deben salir ordenados: %q antes que %q", cl.Components[i-1].Name, cl.Components[i].Name)
		}
	}
	for _, f := range []string{"Count", "Sum", "Filter", "Each"} {
		if _, ok := cl.Functions[f]; !ok {
			t.Errorf("la librería debe ofrecer la función %s", f)
		}
	}
	for _, a := range []string{"@Run", "@Set", "@Reset"} {
		found := false
		for _, x := range cl.Actions {
			found = found || x == a
		}
		if !found {
			t.Errorf("falta la acción %s", a)
		}
	}
}

func TestMapToolCandidateToComponent(t *testing.T) {
	prim := MapToolCandidateToComponent(ToolCandidate{Name: "walk", Description: "d", Primitive: true})
	if prim.Type != ComponentMutation || prim.Name != "Walk" || prim.ToolName != "walk" {
		t.Errorf("primitivo walk: %+v", prim)
	}
	for _, c := range []struct {
		name     string
		typ      ComponentType
		wantName string
	}{
		{"getThing", ComponentCard, "GetThing"},
		{"describe", ComponentCard, "Describe"},
		{"machine_state", ComponentCard, "MachineState"},
		{"queryThing", ComponentQuery, "QueryThing"},
		{"cal_check", ComponentQuery, "CalCheck"},
		{"cal_openings", ComponentQuery, "CalOpenings"},
		{"list", ComponentTable, "List"},
		{"machine_history", ComponentTable, "MachineHistory"},
		{"createThing", ComponentMutation, "CreateThing"},
		{"saveThing", ComponentMutation, "SaveThing"},
		{"addThing", ComponentMutation, "AddThing"},
		{"chartThing", ComponentChart, "ChartThing"},
		{"dashboardThing", ComponentChart, "DashboardThing"},
		{"unknownThing", ComponentGeneric, "UnknownThing"},
	} {
		got := MapToolCandidateToComponent(ToolCandidate{Name: c.name, Description: "d"})
		if got.Type != c.typ {
			t.Errorf("%s -> type %s, want %s", c.name, got.Type, c.typ)
		}
		if got.Name != c.wantName {
			t.Errorf("%s -> Name %q, want %q", c.name, got.Name, c.wantName)
		}
		if got.ToolName != c.name {
			t.Errorf("%s -> ToolName %q, want %q", c.name, got.ToolName, c.name)
		}
	}
	// El esquema de entrada pasa como propiedades; sin esquema, propiedades vacías (no nil).
	if got := MapToolCandidateToComponent(ToolCandidate{Name: "x"}); got.Props == nil {
		t.Error("Props nunca es nil")
	}
	for _, ct := range []ComponentType{ComponentQuery, ComponentMutation, ComponentCard, ComponentTable, ComponentChart, ComponentGeneric} {
		if ct.String() == "" {
			t.Errorf("el tipo %d no tiene nombre", ct)
		}
	}
}

// Criterio de la spec: generar el prompt de 200 herramientas en menos de 10 ms.
func TestGeneratePrompt_Performance200Tools(t *testing.T) {
	var cat []ToolCandidate
	for i := 0; i < 200; i++ {
		cat = append(cat, ToolCandidate{
			Name: "ns.Fn" + strings.Repeat("x", i%5) + string(rune('A'+i%26)), Description: "tool", Namespace: "ns",
			InputSchema: map[string]any{"type": "object", "properties": map[string]any{"a": map[string]any{"type": "string"}}},
		})
	}
	GeneratePrompt(PromptOptions{Tools: cat}) // calentamiento
	best := time.Hour
	for i := 0; i < 5; i++ {
		start := time.Now()
		GeneratePrompt(PromptOptions{Tools: cat, ToolCalls: true, Bindings: true})
		if d := time.Since(start); d < best {
			best = d
		}
	}
	// Margen 5x: el criterio es 10 ms, pero la prueba no debe ser frágil bajo -race ni con la máquina cargada.
	if best > 50*time.Millisecond {
		t.Errorf("200 herramientas: %v (criterio 10 ms)", best)
	}
}

func TestGeneratePrompt_Concurrent(t *testing.T) {
	done := make(chan struct{})
	for i := 0; i < 16; i++ {
		go func() {
			defer func() { done <- struct{}{} }()
			for j := 0; j < 20; j++ {
				GeneratePrompt(PromptOptions{Tools: sampleCatalog(), ToolCalls: true, Bindings: true})
			}
		}()
	}
	for i := 0; i < 16; i++ {
		<-done
	}
}

func TestGeneratePrompt_Deterministic(t *testing.T) {
	a := GeneratePrompt(PromptOptions{Tools: sampleCatalog(), ToolCalls: true, Bindings: true})
	for i := 0; i < 50; i++ {
		if got := GeneratePrompt(PromptOptions{Tools: sampleCatalog(), ToolCalls: true, Bindings: true}); got != a {
			t.Fatalf("iteration %d: prompt is not deterministic", i)
		}
	}
}

func realistic49ToolCatalog() []ToolCandidate {
	catalog := make([]ToolCandidate, 0, 49)
	schemaObj := func(fields ...string) map[string]any {
		props := map[string]any{}
		for _, f := range fields {
			props[f] = map[string]any{
				"type":        "string",
				"description": "Detailed operational field description for " + f + " used during schema validation and agent guidance.",
			}
		}
		return map[string]any{
			"type":                 "object",
			"properties":           props,
			"required":             fields[:1],
			"additionalProperties": false,
		}
	}
	verbs := []string{"Create", "Get", "List", "Update", "Advance", "Claim", "Assign"}
	for i := 0; i < 49; i++ {
		ns := "work_orders"
		if i < 13 {
			ns = ""
		} else if i >= 46 {
			ns = "issues"
		}
		name := verbs[i%len(verbs)] + "Resource" + string(rune('A'+i%26))
		if ns != "" {
			name = ns + "." + name
		}
		catalog = append(catalog, ToolCandidate{
			Name:        name,
			Namespace:   ns,
			Primitive:   ns == "",
			Description: "Execute domain operation " + name + " against the operational substrate with full FSM guard enforcement and typed error reporting for agents.",
			InputSchema: schemaObj("id", "title", "status", "notes", "payload"),
		})
	}
	return catalog
}

func TestGeneratePrompt_CompactSizeAndSignatures(t *testing.T) {
	cat := realistic49ToolCatalog()
	jsonBytes, err := json.Marshal(cat)
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	prompt := GeneratePrompt(PromptOptions{Tools: cat, ToolCalls: true, Bindings: true})

	ratio := float64(len(prompt)) / float64(len(jsonBytes))
	if len(prompt) > len(jsonBytes)/2 {
		t.Fatalf("prompt size %d bytes exceeds 50%% of equivalent JSON %d bytes (ratio=%.1f%%)", len(prompt), len(jsonBytes), ratio*100)
	}
	if !strings.Contains(prompt, "work_orders.CreateResource") || !strings.Contains(prompt, "id:str!") {
		t.Errorf("expected compact signature with exact ToolName and required marker id:str! in prompt:\n%s", prompt[:min(len(prompt), 1200)])
	}
}

func TestMapToolCandidateToComponent_NamespacedVerbs(t *testing.T) {
	cases := []struct {
		tool     ToolCandidate
		wantType ComponentType
		wantName string
	}{
		{ToolCandidate{Name: "work_orders.CreateOrder", Namespace: "work_orders"}, ComponentMutation, "WorkOrdersCreateOrder"},
		{ToolCandidate{Name: "work_orders.AdvanceOrder", Namespace: "work_orders"}, ComponentMutation, "WorkOrdersAdvanceOrder"},
		{ToolCandidate{Name: "work_orders.ClaimOrder", Namespace: "work_orders"}, ComponentMutation, "WorkOrdersClaimOrder"},
		{ToolCandidate{Name: "work_orders.ListOrders", Namespace: "work_orders"}, ComponentTable, "WorkOrdersListOrders"},
		{ToolCandidate{Name: "work_orders.GetOrder", Namespace: "work_orders"}, ComponentCard, "WorkOrdersGetOrder"},
		{ToolCandidate{Name: "issues.CreateIssue", Namespace: "issues"}, ComponentMutation, "IssuesCreateIssue"},
		{ToolCandidate{Name: "issues.GetIssue", Namespace: "issues"}, ComponentCard, "IssuesGetIssue"},
		{ToolCandidate{Name: "analytics.ReportDowntime", Namespace: "analytics"}, ComponentChart, "AnalyticsReportDowntime"},
		{ToolCandidate{Name: "query", Primitive: true}, ComponentQuery, "Query"},
		{ToolCandidate{Name: "molu_help", Primitive: true}, ComponentGeneric, "MoluHelp"},
	}
	for _, tc := range cases {
		got := MapToolCandidateToComponent(tc.tool)
		if got.Type != tc.wantType {
			t.Errorf("%s: got type %s, want %s", tc.tool.Name, got.Type, tc.wantType)
		}
		if got.Name != tc.wantName {
			t.Errorf("%s: got Name %q, want %q", tc.tool.Name, got.Name, tc.wantName)
		}
		if got.ToolName != tc.tool.Name {
			t.Errorf("%s: got ToolName %q, want %q", tc.tool.Name, got.ToolName, tc.tool.Name)
		}
	}
}

func TestMapCatalogToLibrary_AtLeastFiveTypesAndUniqueNames(t *testing.T) {
	catalog := []ToolCandidate{
		{Name: "describe", Primitive: true},
		{Name: "get", Primitive: true},
		{Name: "list", Primitive: true},
		{Name: "create", Primitive: true},
		{Name: "query", Primitive: true},
		{Name: "walk", Primitive: true},
		{Name: "machine_state", Primitive: true},
		{Name: "machine_history", Primitive: true},
		{Name: "cal_check", Primitive: true},
		{Name: "molu_help", Primitive: true},
		{Name: "work_orders.CreateOrder", Namespace: "work_orders"},
		{Name: "work_orders.GetOrder", Namespace: "work_orders"},
		{Name: "work_orders.ListOrders", Namespace: "work_orders"},
		{Name: "work_orders.AdvanceOrder", Namespace: "work_orders"},
		{Name: "issues.CreateIssue", Namespace: "issues"},
		{Name: "issues.GetIssue", Namespace: "issues"},
		{Name: "analytics.ChartMetrics", Namespace: "analytics"},
	}
	cl := MapCatalogToLibrary(catalog)
	if len(cl.Components) != len(catalog) {
		t.Fatalf("got %d components, want %d", len(cl.Components), len(catalog))
	}

	typesSeen := map[ComponentType]bool{}
	namesSeen := map[string]bool{}
	toolsSeen := map[string]bool{}
	for _, c := range cl.Components {
		typesSeen[c.Type] = true
		if namesSeen[c.Name] {
			t.Errorf("duplicate component Name %q", c.Name)
		}
		namesSeen[c.Name] = true
		if toolsSeen[c.ToolName] {
			t.Errorf("duplicate ToolName %q", c.ToolName)
		}
		toolsSeen[c.ToolName] = true
	}
	if len(typesSeen) < 5 {
		t.Errorf("expected at least 5 distinct component types, got %d (%v)", len(typesSeen), typesSeen)
	}
}
