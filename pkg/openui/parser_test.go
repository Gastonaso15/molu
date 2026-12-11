package openui

import (
	"strings"
	"testing"
	"time"
)

// parseWithin ejecuta Parse con un límite de tiempo: si el parser no termina el
// test falla en vez de colgar toda la suite.
func parseWithin(t *testing.T, input string, limit time.Duration) *ParseResult {
	t.Helper()
	type outcome struct {
		res *ParseResult
		pnc any
	}
	done := make(chan outcome, 1)
	go func() {
		defer func() {
			if r := recover(); r != nil {
				done <- outcome{pnc: r}
			}
		}()
		done <- outcome{res: Parse(input)}
	}()
	select {
	case o := <-done:
		if o.pnc != nil {
			t.Fatalf("Parse entró en pánico con %q: %v", abbreviate(input), o.pnc)
		}
		if o.res == nil {
			t.Fatalf("Parse devolvió nil con %q", abbreviate(input))
		}
		return o.res
	case <-time.After(limit):
		t.Fatalf("Parse no termina en %v con %q (len %d)", limit, abbreviate(input), len(input))
		return nil
	}
}

func abbreviate(s string) string {
	if len(s) > 40 {
		return s[:40] + "…"
	}
	return s
}

func tokenValues(input string) []string {
	var out []string
	for _, tok := range (&Tokenizer{input: input}).Tokenize() {
		if tok.Type != TokenEOF {
			out = append(out, tok.Value)
		}
	}
	return out
}

// Regresión: un '$' inicial no cumplía la condición del bucle de identificadores,
// la posición no avanzaba y el tokenizador no terminaba nunca.
func TestTokenizer_DollarVariablesAdvance(t *testing.T) {
	done := make(chan []string, 1)
	go func() { done <- tokenValues(`$title = "x" $a1 $_b $`) }()
	select {
	case got := <-done:
		want := []string{"$title", "=", "x", "$a1", "$_b", "$"}
		if strings.Join(got, "|") != strings.Join(want, "|") {
			t.Errorf("tokens = %q, want %q", got, want)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("el tokenizador no termina con variables $")
	}
}

func TestTokenizer_BasicTokens(t *testing.T) {
	got := tokenValues(`root = Stack([a, b])`)
	want := []string{"root", "=", "Stack", "(", "[", "a", ",", "b", "]", ")"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("tokens = %q, want %q", got, want)
	}
	// Una cadena sin cerrar no cuelga ni entra en pánico.
	parseWithin(t, `root = "sin cerrar`, 3*time.Second)
}

func TestParse_Literals(t *testing.T) {
	for _, c := range []struct{ in, text string }{
		{`root = "hola"`, "hola"},
		{`root = 5`, "5"},
	} {
		res := parseWithin(t, c.in, 3*time.Second)
		if res.Root == nil || len(res.Errors) != 0 || res.Root.Props["text"] != c.text {
			t.Errorf("%q -> root=%+v errors=%v, want text %q", c.in, res.Root, res.Errors, c.text)
		}
	}
	if res := parseWithin(t, "", time.Second); res.Root != nil || len(res.Errors) != 0 {
		t.Errorf("entrada vacía: root=%v errors=%v", res.Root, res.Errors)
	}
}

// Las variables reactivas son parte central de OpenUI Lang y el prompt de molu las enseña.
func TestParse_ReactiveVariablesDoNotHang(t *testing.T) {
	// Solo se exige que terminen y devuelvan un resultado: evaluar programas de varias statements
	// es una brecha conocida (ver TestParse_MultipleStatements_KnownGap).
	for _, in := range []string{
		"$title = \"\"\n$priority = \"medium\"\n",
		"$title = \"\"\nroot = \"x\"\n",
		"root = \"x\"\n$title = \"\"\n",
		"a = $x\nroot = a\n",
	} {
		parseWithin(t, in, 3*time.Second)
	}
	if res := parseWithin(t, `root = $x`, 3*time.Second); res.Root == nil {
		t.Error("una referencia a variable como única statement debe evaluarse")
	}
}

// RF-3: una entrada inválida falla con gracia (ParseResult), sin pánico ni bucle.
func TestParse_TerminatesOnHostileInput(t *testing.T) {
	cases := map[string]string{
		"vacía":                    "",
		"solo asignación":          "root =",
		"corchete sin cerrar":      "root = Stack([",
		"paréntesis de cierre":     "root = )))",
		"símbolos sueltos":         "@@@@",
		"bytes nulos y no UTF-8":   "\x00\xff\xfe",
		"llamada sin asignación":   `Text("x")`,
		"dos identificadores":      "foo bar",
		"paréntesis de apertura":   "(",
		"muchos paréntesis":        strings.Repeat("(", 50000),
		"cadena sin cerrar":        `root = "abc`,
		"identificador enorme":     "root = " + strings.Repeat("a", 200000),
		"acción vacía":             "root = Foo(@Run())",
		"anidamiento moderado":     "root = " + strings.Repeat("Stack([", 200),
		"anidamiento extremo":      "root = " + strings.Repeat("Stack([", 100000),
		"solo variables":           strings.Repeat("$a ", 20000),
		"asignaciones encadenadas": strings.Repeat("a = ", 5000) + "1",
		"saltos de línea":          strings.Repeat("\n", 100000),
	}
	for name, in := range cases {
		t.Run(name, func(t *testing.T) { parseWithin(t, in, 10*time.Second) })
	}
}

func TestParse_DepthAndSizeLimits(t *testing.T) {
	res := parseWithin(t, "root = "+strings.Repeat("(", maxParseDepth+50), 10*time.Second)
	if !strings.Contains(strings.Join(res.Errors, " "), "profundo") {
		t.Errorf("el anidamiento excesivo debe informarse: %v", res.Errors)
	}
	big := "root = \"" + strings.Repeat("x", maxInputBytes) + "\""
	res = parseWithin(t, big, 5*time.Second)
	if res.Root != nil || !strings.Contains(strings.Join(res.Errors, " "), "demasiado grande") {
		t.Errorf("una entrada de más de %d bytes se rechaza con un error: root=%v errors=%v", maxInputBytes, res.Root, res.Errors)
	}
}

// El parser se puede usar desde varios hilos a la vez (cada Parse crea su propio estado).
func TestParse_Concurrent(t *testing.T) {
	done := make(chan struct{})
	for i := 0; i < 16; i++ {
		go func() {
			defer func() { done <- struct{}{} }()
			for j := 0; j < 50; j++ {
				if r := Parse(`root = "x"`); r.Root == nil {
					t.Error("root nulo")
					return
				}
			}
		}()
	}
	for i := 0; i < 16; i++ {
		<-done
	}
}

func TestParse_ComponentCalls(t *testing.T) {
	res := parseWithin(t, "root = Stack([header])\nheader = CardHeader(\"User Tools\")\n", 3*time.Second)
	if len(res.Errors) != 0 {
		t.Fatalf("unexpected errors: %v", res.Errors)
	}
	if res.Root == nil || res.Root.Type != "Stack" {
		t.Fatalf("expected Root.Type=Stack, got %+v", res.Root)
	}
	if len(res.Root.Children) != 1 {
		t.Fatalf("expected 1 child under Stack, got %d (%+v)", len(res.Root.Children), res.Root.Children)
	}
	child := res.Root.Children[0]
	if child.Type != "CardHeader" || child.Props["text"] != "User Tools" {
		t.Fatalf("expected CardHeader(\"User Tools\"), got %+v", child)
	}
}

func TestParse_MultipleStatements(t *testing.T) {
	res := parseWithin(t, "header = \"cabecera\"\nroot = header", 3*time.Second)
	if len(res.Errors) != 0 {
		t.Fatalf("unexpected errors: %v", res.Errors)
	}
	if res.Root == nil || res.Root.Props["text"] != "cabecera" {
		t.Fatalf("expected Root text \"cabecera\", got %+v", res.Root)
	}
}

func TestParse_FullProgramWithActionsVariablesAndForwardRefs(t *testing.T) {
	prog := `
$title = "Bomba principal"
$priority = "high"

root = Stack([header, form, tbl])
header = CardHeader($title)
form = Form("create", submitBtn, [Input("title", $title)])
submitBtn = Button("Crear Orden", @Run("work_orders.CreateOrder", title: $title, priority: $priority), @Set($priority, "medium"), @Reset($title))
tbl = Table([Col("Title", orders.rows.title), Col("Priority", orders.rows.priority)])
`
	res := parseWithin(t, prog, 3*time.Second)
	if len(res.Errors) != 0 {
		t.Fatalf("unexpected errors: %v", res.Errors)
	}
	if res.Root == nil || res.Root.Type != "Stack" || len(res.Root.Children) != 3 {
		t.Fatalf("expected Stack with 3 children, got %+v", res.Root)
	}
	header := res.Root.Children[0]
	if header.Type != "CardHeader" || header.Props["text"] != "Bomba principal" {
		t.Fatalf("expected resolved $title on CardHeader, got %+v", header)
	}
	form := res.Root.Children[1]
	if form.Type != "Form" || len(form.Children) < 2 {
		t.Fatalf("expected Form with Button and Input children, got %+v", form)
	}
	btn := form.Children[0]
	if btn.Type != "Button" || len(btn.Actions) != 3 {
		t.Fatalf("expected Button with 3 actions (@Run, @Set, @Reset), got %+v", btn)
	}
	run := btn.Actions[0]
	if run.Name != "@Run" || run.Tool != "work_orders.CreateOrder" || run.NamedArgs["title"] != "Bomba principal" {
		t.Fatalf("unexpected @Run action: %+v", run)
	}
	state, _ := res.Meta["state"].(map[string]any)
	if state["title"] != "Bomba principal" || state["priority"] != "high" {
		t.Fatalf("expected initial state in Meta, got %v", res.Meta)
	}
}

func TestParse_CircularReferenceDoesNotHang(t *testing.T) {
	res := parseWithin(t, "a = b\nb = a\nroot = a\n", 3*time.Second)
	if len(res.Errors) == 0 {
		t.Fatalf("expected circular reference error, got none (root=%+v)", res.Root)
	}
}

func TestParse_ArithmeticAndCodeFences(t *testing.T) {
	res := parseWithin(t, "```openui\nroot = 2 + 3 * 4\n```", 3*time.Second)
	if len(res.Errors) != 0 || res.Root == nil || res.Root.Props["text"] != "14" {
		t.Fatalf("expected arithmetic result 14, got root=%+v errors=%v", res.Root, res.Errors)
	}
}

func TestParse_SetActionPreservesTargetVarNameAndStateRef(t *testing.T) {
	prog := `
$filter = "OPEN"
root = Stack([btn, lbl])
btn = Button("Switch", @Set($filter, "CLOSED"))
lbl = $filter
`
	res := Parse(prog)
	if len(res.Errors) != 0 || res.Root == nil || len(res.Root.Children) != 2 {
		t.Fatalf("unexpected parse result: root=%+v errs=%v", res.Root, res.Errors)
	}
	btn := res.Root.Children[0]
	if len(btn.Actions) != 1 || btn.Actions[0].Name != "@Set" {
		t.Fatalf("expected @Set action on btn, got %+v", btn.Actions)
	}
	if len(btn.Actions[0].Args) < 2 || btn.Actions[0].Args[0] != "$filter" || btn.Actions[0].Args[1] != "CLOSED" {
		t.Fatalf("expected @Set args [$filter, CLOSED], got %#v", btn.Actions[0].Args)
	}
	lbl := res.Root.Children[1]
	if lbl.Props["text"] != "OPEN" || lbl.Props["state_ref"] != "$filter" {
		t.Fatalf("expected lbl props text=OPEN and state_ref=$filter, got %#v", lbl.Props)
	}
}

func TestParse_ButtonWithNamedActionAndRefAction(t *testing.T) {
	prog := `
act = @Run("find", {entity: "asset"})
root = Stack([b1, b2, b3])
b1 = Button("Listar activos", act)
b2 = Button("Buscar", onClick: @Run("list", {entity: "asset"}))
b3 = Button("Fijar", action: @Set($mode, "live"))
`
	res := Parse(prog)
	if len(res.Errors) != 0 || res.Root == nil || len(res.Root.Children) != 3 {
		t.Fatalf("unexpected parse result: root=%+v errs=%v", res.Root, res.Errors)
	}
	b1 := res.Root.Children[0]
	if len(b1.Actions) != 1 || b1.Actions[0].Name != "@Run" || b1.Actions[0].Tool != "find" {
		t.Fatalf("expected b1 to inherit @Run find from ref act, got actions=%+v children=%+v", b1.Actions, b1.Children)
	}
	b2 := res.Root.Children[1]
	if len(b2.Actions) != 1 || b2.Actions[0].Name != "@Run" || b2.Actions[0].Tool != "list" {
		t.Fatalf("expected b2 to inherit @Run list from named arg onClick, got actions=%+v props=%+v", b2.Actions, b2.Props)
	}
	b3 := res.Root.Children[2]
	if len(b3.Actions) != 1 || b3.Actions[0].Name != "@Set" || len(b3.Actions[0].Args) < 2 || b3.Actions[0].Args[0] != "$mode" {
		t.Fatalf("expected b3 to inherit @Set from named arg action, got actions=%+v", b3.Actions)
	}
}

func TestParse_NamedArgStateRefPreserved(t *testing.T) {
	prog := `
$estado = "TODAS"
$tab = "resumen"
$sel = ""
root = Tabs([tab1, tbl], active: $tab)
tab1 = Tab("Resumen", id: "resumen")
tbl = Table(rows: [{id: "WO-1", estado: "draft"}], filterField: "estado", filterValue: $estado, selectTo: $sel)
`
	res := Parse(prog)
	if len(res.Errors) != 0 || res.Root == nil || len(res.Root.Children) != 2 {
		t.Fatalf("unexpected parse result: root=%+v errs=%v", res.Root, res.Errors)
	}
	if res.Root.Props["active"] != "resumen" {
		t.Fatalf("expected root active prop=resumen, got %#v", res.Root.Props["active"])
	}
	if res.Root.State["active"] != "$tab" {
		t.Fatalf("expected root state[active]=$tab, got %#v", res.Root.State)
	}
	tbl := res.Root.Children[1]
	if tbl.Props["filterValue"] != "TODAS" {
		t.Fatalf("expected tbl filterValue=TODAS, got %#v", tbl.Props["filterValue"])
	}
	if tbl.State["filterValue"] != "$estado" || tbl.State["selectTo"] != "$sel" {
		t.Fatalf("expected tbl state refs for filterValue and selectTo, got %#v", tbl.State)
	}
}

func TestParse_TabsAndBadgeProgram(t *testing.T) {
	prog := `
$tab = "resumen"
root = Tabs([t1, t2], active: $tab)
t1 = Tab("Resumen", id: "resumen", [Badge("OK", variant: "ok"), Divider()])
t2 = Tab("Detalle", id: "detalle", [Card("Info", [])])
`
	res := Parse(prog)
	if len(res.Errors) != 0 || res.Root == nil {
		t.Fatalf("expected clean parse for Tabs/Tab/Badge/Divider, got root=%+v errs=%v", res.Root, res.Errors)
	}
	if res.Root.Type != "Tabs" || len(res.Root.Children) != 2 || res.Root.State["active"] != "$tab" {
		t.Fatalf("unexpected Tabs root: %+v", res.Root)
	}
	t1 := res.Root.Children[0]
	if t1.Type != "Tab" || t1.Props["id"] != "resumen" || len(t1.Children) != 2 {
		t.Fatalf("unexpected first Tab: %+v", t1)
	}
	if t1.Children[0].Type != "Badge" || t1.Children[1].Type != "Divider" {
		t.Fatalf("expected Badge and Divider children inside Tab, got %+v", t1.Children)
	}
}
