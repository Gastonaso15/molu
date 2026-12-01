package openui

import (
	"fmt"
	"sort"
	"strings"

	"github.com/Gastonaso15/molu/pkg/rpi"
)

// ToolCandidate es el tipo de molu/pkg/rpi reexportado para comodidad.
type ToolCandidate = rpi.ToolCandidate

// ComponentType es el tipo de componente OpenUI que se generará para una herramienta.
type ComponentType int

const (
	// ComponentQuery representa una herramienta de consulta (Query) que devuelve datos.
	ComponentQuery ComponentType = iota
	// ComponentMutation representa una herramienta de mutación (Mutation) que modifica datos.
	ComponentMutation
	// ComponentCard representa una herramienta que se muestra en una tarjeta.
	ComponentCard
	// ComponentTable representa una herramienta que muestra datos en tabla.
	ComponentTable
	// ComponentChart representa una herramienta que muestra un chart/gráfico.
	ComponentChart
	// ComponentGeneric representa un componente genérico para herramientas sin mapping específico.
	ComponentGeneric
)

// String devuelve el nombre legible del tipo de componente.
func (c ComponentType) String() string {
	switch c {
	case ComponentQuery:
		return "Query"
	case ComponentMutation:
		return "Mutation"
	case ComponentCard:
		return "Card"
	case ComponentTable:
		return "Table"
	case ComponentChart:
		return "Chart"
	case ComponentGeneric:
		return "Generic"
	default:
		return "Unknown"
	}
}

// ComponentDef es la definición de un componente OpenUI que mapea a una ToolCandidate.
type ComponentDef struct {
	// Name es el identificador único del componente en OpenUI Lang (PascalCase sin puntos).
	Name string
	// ToolName es el nombre exacto de la herramienta MCP para invocar con @Run.
	ToolName string
	// Type es el tipo categoría del componente.
	Type ComponentType
	// Props son las propiedades mapeadas desde el inputSchema de la herramienta.
	Props map[string]any
	// Actions son las acciones asociadas (@Run, @Set, @Reset).
	Actions []string
	// Description es la descripción de la herramienta para el system prompt.
	Description string
}

// ComponentLibrary es una colección de definiciones de componentes que el modelo
// puede usar para generar OpenUI Lang. Este es el equivalente Go a
// @openuidev/lang-core's createLibrary.
type ComponentLibrary struct {
	// Root es el componente entry point (ej. "root = Stack([...])").
	Root string
	// Components es la lista de definiciones de componentes disponibles.
	Components []ComponentDef
	// Functions son las funciones @-prefijadas disponibles (ej. @Count, @Sum).
	Functions map[string]any
	// Actions son las acciones disponibles (ej. @Run, @Set, @Reset).
	Actions []string
}

// NewComponentLibrary crea una nueva librería de componentes vacía con un root por defecto.
func NewComponentLibrary() *ComponentLibrary {
	return &ComponentLibrary{
		Root: "root",
	}
}

// AddComponent agrega una definición de componente a la librería.
func (cl *ComponentLibrary) AddComponent(c ComponentDef) {
	cl.Components = append(cl.Components, c)
}

// SortComponents ordena los componentes por nombre para consistencia en el output.
func (cl *ComponentLibrary) SortComponents() {
	sort.Slice(cl.Components, func(i, j int) bool {
		return cl.Components[i].Name < cl.Components[j].Name
	})
}

// GenerateSystemPrompt genera el system prompt de OpenUI Lang a partir de la librería de componentes.
// La salida es determinista y compacta (firmas tipadas abreviadas en lugar de JSON Schema completo).
func (cl *ComponentLibrary) GenerateSystemPrompt() string {
	var sb strings.Builder

	sb.WriteString("You are an AI assistant that generates OpenUI Lang, a compact streaming-first UI language.\n")
	sb.WriteString("Each line is an assignment: identifier = Expression. Entry point MUST be 'root'.\n\n")

	sb.WriteString("## Component Library ##\n\n")

	if len(cl.Functions) > 0 {
		sb.WriteString("-- Functions --\n")
		fnNames := make([]string, 0, len(cl.Functions))
		for name := range cl.Functions {
			fnNames = append(fnNames, name)
		}
		sort.Strings(fnNames)
		for _, name := range fnNames {
			sb.WriteString(fmt.Sprintf("%s(%s)\n", name, formatFunctionParams(cl.Functions[name])))
		}
		sb.WriteString("\n")
	}

	if len(cl.Actions) > 0 {
		sb.WriteString("-- Actions --\n")
		sb.WriteString(strings.Join(cl.Actions, ", "))
		sb.WriteString("\n\n")
	}

	sb.WriteString("-- Components --\n")
	for _, comp := range cl.Components {
		toolName := comp.ToolName
		if toolName == "" {
			toolName = comp.Name
		}
		params := formatSchema(comp.Props)
		desc := truncateSummary(comp.Description, 100)
		if desc != "" {
			sb.WriteString(fmt.Sprintf("%s[%s] @Run(%q%s): %s\n", comp.Name, comp.Type.String(), toolName, formatParamSuffix(params), desc))
		} else {
			sb.WriteString(fmt.Sprintf("%s[%s] @Run(%q%s)\n", comp.Name, comp.Type.String(), toolName, formatParamSuffix(params)))
		}
	}
	sb.WriteString("\n")

	sb.WriteString("-- Reactive Variables --\n")
	sb.WriteString("$title = \"\"\n")
	sb.WriteString("$priority = \"medium\"\n\n")

	sb.WriteString("-- Instructions --\n")
	sb.WriteString("Compose 'root' using Stack/Row/Card/KPI/Table/Form/Button/Chart(title, labels:[...], values:[...], kind:\"bar\"|\"donut\"|\"line\"), $variables, @Run, @Set and @Reset.\n")
	sb.WriteString("Never invent data. Do not type literal numbers into Chart values or KPI values unless the user gave them: query the real data with a read component (List*) and compute with Count(of: query) or Count(of: Filter(on: query.field, where: value)). Keep each numeric argument within its declared maximum (e.g. use limit: 100, never more than 200).\n")
	sb.WriteString(`Example:
root = Stack([header, form, listBtn, metrics, tbl])
header = CardHeader("Operations")
form = Form("search", submitBtn, [])
submitBtn = Button("Search", @Run("find", {entity: "asset"}))
listBtn = Button("List", @Run("list", {}))
metrics = Chart("By state", labels: ["open", "closed"], values: [Count(of: Filter(on: rows.state, where: "open")), Count(of: Filter(on: rows.state, where: "closed"))], kind: "donut")
tbl = Table([Col("Title", rows.title), Col("Priority", rows.priority)])
`)
	sb.WriteString("\n-- End Library --\n")

	return sb.String()
}

func formatParamSuffix(params string) string {
	if params == "" || params == "{}" {
		return ""
	}
	return ", " + params
}

func truncateSummary(s string, maxRunes int) string {
	s = strings.Join(strings.Fields(strings.TrimSpace(s)), " ")
	if maxRunes <= 0 {
		return s
	}
	runes := []rune(s)
	if len(runes) <= maxRunes {
		return s
	}
	return string(runes[:maxRunes-3]) + "..."
}

// formatFunctionParams formatea deterministamente los parámetros de una función.
func formatFunctionParams(def any) string {
	switch v := def.(type) {
	case map[string]any:
		keys := make([]string, 0, len(v))
		for k := range v {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		params := make([]string, 0, len(keys))
		for _, k := range keys {
			params = append(params, fmt.Sprintf("%s: %v", k, v[k]))
		}
		return strings.Join(params, ", ")
	case string:
		return v
	default:
		return fmt.Sprintf("%v", def)
	}
}

// formatSchema formatea un JSON Schema o mapa de propiedades en una firma tipada compacta.
func formatSchema(props map[string]any) string {
	if len(props) == 0 {
		return "{}"
	}
	if rawProps, ok := props["properties"].(map[string]any); ok {
		if len(rawProps) == 0 {
			return "{}"
		}
		req := requiredSet(props["required"])
		keys := make([]string, 0, len(rawProps))
		for k := range rawProps {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		parts := make([]string, 0, len(keys))
		for _, k := range keys {
			mark := ""
			if req[k] {
				mark = "!"
			}
			parts = append(parts, fmt.Sprintf("%s:%s%s", k, shortSchemaType(rawProps[k]), mark))
		}
		return strings.Join(parts, ", ")
	}

	keys := make([]string, 0, len(props))
	for k := range props {
		if k == "type" || k == "required" || k == "additionalProperties" {
			continue
		}
		keys = append(keys, k)
	}
	if len(keys) == 0 {
		return "{}"
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s:%s", k, shortSchemaType(props[k])))
	}
	return strings.Join(parts, ", ")
}

func requiredSet(v any) map[string]bool {
	out := map[string]bool{}
	switch req := v.(type) {
	case []string:
		for _, r := range req {
			out[r] = true
		}
	case []any:
		for _, r := range req {
			if s, ok := r.(string); ok {
				out[s] = true
			}
		}
	}
	return out
}

func shortSchemaType(v any) string {
	switch t := v.(type) {
	case string:
		return abbreviateType(t)
	case map[string]any:
		if s, ok := t["type"].(string); ok {
			return abbreviateType(s)
		}
	}
	return "any"
}

func abbreviateType(t string) string {
	switch strings.ToLower(strings.TrimSpace(t)) {
	case "string":
		return "str"
	case "integer":
		return "int"
	case "number":
		return "num"
	case "boolean":
		return "bool"
	case "object":
		return "obj"
	case "array":
		return "arr"
	case "":
		return "any"
	default:
		return t
	}
}

// MapToolCandidateToComponent mapea un ToolCandidate de molu a una ComponentDef de OpenUI.
// Extrae el verbo real tras el namespace (si existe) para clasificar en Query, Mutation,
// Table, Card, Chart o Generic, conservando un Name OpenUI único y el ToolName MCP exacto.
func MapToolCandidateToComponent(tc ToolCandidate) ComponentDef {
	compType := classifyComponentType(tc.Name)
	name := toOpenUIComponentName(tc.Name)

	props := make(map[string]any)
	if tc.InputSchema != nil {
		props = tc.InputSchema
	}

	var actions []string
	switch compType {
	case ComponentQuery, ComponentTable, ComponentCard, ComponentChart:
		actions = []string{"@Run"}
	case ComponentMutation:
		actions = []string{"@Run", "@Reset"}
	default:
		actions = []string{"@Run", "@Set", "@Reset"}
	}

	return ComponentDef{
		Name:        name,
		ToolName:    tc.Name,
		Type:        compType,
		Props:       props,
		Actions:     actions,
		Description: tc.Description,
	}
}

var componentVerbRules = []struct {
	typ      ComponentType
	prefixes []string
	exact    []string
}{
	{
		typ:      ComponentChart,
		prefixes: []string{"chart", "graph", "metric", "report", "dashboard", "stats"},
	},
	{
		typ:      ComponentTable,
		prefixes: []string{"list", "table", "grid", "search", "find"},
		exact:    []string{"machine_history"},
	},
	{
		typ:      ComponentCard,
		prefixes: []string{"get", "card", "detail"},
		exact:    []string{"describe", "machine_state"},
	},
	{
		typ:      ComponentQuery,
		prefixes: []string{"query", "check", "openings"},
		exact:    []string{"cal_check", "cal_openings"},
	},
	{
		typ:      ComponentMutation,
		prefixes: []string{"create", "update", "save", "add", "post", "advance", "claim", "assign", "register", "record", "settle", "publish", "set", "execute", "confirm"},
		exact:    []string{"walk", "cal_propose", "cal_confirm"},
	},
}

func classifyComponentType(toolName string) ComponentType {
	op := toolName
	if idx := strings.LastIndexByte(toolName, '.'); idx >= 0 {
		op = toolName[idx+1:]
	}
	lowerOp := strings.ToLower(strings.TrimSpace(op))

	for _, rule := range componentVerbRules {
		for _, ex := range rule.exact {
			if lowerOp == ex {
				return rule.typ
			}
		}
		for _, p := range rule.prefixes {
			if strings.HasPrefix(lowerOp, p) {
				return rule.typ
			}
		}
	}
	if strings.Contains(lowerOp, "history") {
		return ComponentTable
	}
	return ComponentGeneric
}

// toOpenUIComponentName convierte un identificador MCP (con o sin namespace/guiones bajos)
// a un identificador PascalCase válido en OpenUI Lang sin perder diferenciación.
func toOpenUIComponentName(raw string) string {
	parts := strings.FieldsFunc(strings.TrimSpace(raw), func(r rune) bool {
		return r == '.' || r == '_' || r == '-' || r == ' '
	})
	if len(parts) == 0 {
		return ""
	}
	var sb strings.Builder
	for _, part := range parts {
		if part == "" {
			continue
		}
		sb.WriteString(strings.ToUpper(part[:1]) + part[1:])
	}
	return sb.String()
}

// MapCatalogToLibrary toma un slice de ToolCandidate y devuelve un ComponentLibrary
// con todas las herramientas mapeadas a componentes OpenUI con nombres únicos.
func MapCatalogToLibrary(candidates []ToolCandidate) *ComponentLibrary {
	cl := NewComponentLibrary()
	cl.Root = "root"

	usedNames := make(map[string]int, len(candidates))
	for _, tc := range candidates {
		comp := MapToolCandidateToComponent(tc)
		if comp.Name != "" {
			if count := usedNames[comp.Name]; count > 0 {
				comp.Name = fmt.Sprintf("%s_%d", comp.Name, count+1)
			}
			usedNames[comp.Name]++
		}
		cl.AddComponent(comp)
	}

	// Ordenar para consistencia
	cl.SortComponents()

	// Agregar algunas funciones y acciones comunes
	cl.Functions = map[string]any{
		"Count":  map[string]any{"of": "rows"},
		"Sum":    map[string]any{"of": "numericField"},
		"Filter": map[string]any{"on": "field", "where": "condition"},
		"Each":   map[string]any{"over": "list"},
	}
	cl.Actions = []string{"@Run", "@Set", "@Reset", "@ToAssistant"}

	return cl
}