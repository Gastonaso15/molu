package openui

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// TokenType es el tipo de token en el parser de OpenUI Lang.
type TokenType int

const (
	TokenIdent TokenType = iota
	TokenAssign
	TokenStr
	TokenNum
	TokenLPar
	TokenRPar
	TokenLBrack
	TokenRBrack
	TokenLBrace
	TokenRBrace
	TokenComma
	TokenDot
	TokenColon
	TokenAt
	TokenPlus
	TokenMinus
	TokenStar
	TokenSlash
	TokenEOF
)

// Token es un token individual en el análisis léxico.
type Token struct {
	Type  TokenType
	Value string
	Line  int
}

// Tokenizer convierte un string de OpenUI Lang en una lista de tokens.
type Tokenizer struct {
	input string
	pos   int
	line  int
}

// Tokenize analiza el texto de entrada y retorna una lista de tokens.
func (t *Tokenizer) Tokenize() []Token {
	var tokens []Token
	if t.line == 0 {
		t.line = 1
	}

	for t.pos < len(t.input) {
		ch := t.input[t.pos]

		// Saltar whitespace manteniendo número de línea.
		if ch == ' ' || ch == '\t' || ch == '\r' || ch == '\n' {
			if ch == '\n' {
				t.line++
			}
			t.pos++
			continue
		}

		// Comentarios de una línea (//)
		if ch == '/' && t.pos+1 < len(t.input) && t.input[t.pos+1] == '/' {
			for t.pos < len(t.input) && t.input[t.pos] != '\n' {
				t.pos++
			}
			continue
		}

		// Números (enteros y decimales)
		if isDigit(ch) {
			start := t.pos
			hasDot := false
			for t.pos < len(t.input) {
				c := t.input[t.pos]
				if isDigit(c) {
					t.pos++
					continue
				}
				if c == '.' && !hasDot && t.pos+1 < len(t.input) && isDigit(t.input[t.pos+1]) {
					hasDot = true
					t.pos++
					continue
				}
				break
			}
			numStr := t.input[start:t.pos]
			if _, err := strconv.ParseFloat(numStr, 64); err == nil {
				tokens = append(tokens, Token{Type: TokenNum, Value: numStr, Line: t.line})
			}
			continue
		}

		// Strings (comillas dobles)
		if ch == '"' {
			startLine := t.line
			t.pos++ // consumir apertura
			var sb strings.Builder
			for t.pos < len(t.input) && t.input[t.pos] != '"' {
				if t.input[t.pos] == '\\' && t.pos+1 < len(t.input) {
					next := t.input[t.pos+1]
					switch next {
					case 'n':
						sb.WriteByte('\n')
					case 't':
						sb.WriteByte('\t')
					case '"', '\\':
						sb.WriteByte(next)
					default:
						sb.WriteByte(next)
					}
					t.pos += 2
					continue
				}
				if t.input[t.pos] == '\n' {
					t.line++
				}
				sb.WriteByte(t.input[t.pos])
				t.pos++
			}
			if t.pos < len(t.input) && t.input[t.pos] == '"' {
				t.pos++ // consumir cierre
			}
			tokens = append(tokens, Token{Type: TokenStr, Value: sb.String(), Line: startLine})
			continue
		}

		// Identificadores y variables $var
		if isIdentStart(ch) {
			start := t.pos
			t.pos++
			for t.pos < len(t.input) && isIdentPart(t.input[t.pos]) {
				t.pos++
			}
			tokens = append(tokens, Token{Type: TokenIdent, Value: t.input[start:t.pos], Line: t.line})
			continue
		}

		// Símbolos y operadores de un carácter
		switch ch {
		case '=':
			tokens = append(tokens, Token{Type: TokenAssign, Value: "=", Line: t.line})
		case '(':
			tokens = append(tokens, Token{Type: TokenLPar, Value: "(", Line: t.line})
		case ')':
			tokens = append(tokens, Token{Type: TokenRPar, Value: ")", Line: t.line})
		case '[':
			tokens = append(tokens, Token{Type: TokenLBrack, Value: "[", Line: t.line})
		case ']':
			tokens = append(tokens, Token{Type: TokenRBrack, Value: "]", Line: t.line})
		case '{':
			tokens = append(tokens, Token{Type: TokenLBrace, Value: "{", Line: t.line})
		case '}':
			tokens = append(tokens, Token{Type: TokenRBrace, Value: "}", Line: t.line})
		case ',':
			tokens = append(tokens, Token{Type: TokenComma, Value: ",", Line: t.line})
		case '.':
			tokens = append(tokens, Token{Type: TokenDot, Value: ".", Line: t.line})
		case ':':
			tokens = append(tokens, Token{Type: TokenColon, Value: ":", Line: t.line})
		case '@':
			tokens = append(tokens, Token{Type: TokenAt, Value: "@", Line: t.line})
		case '+':
			tokens = append(tokens, Token{Type: TokenPlus, Value: "+", Line: t.line})
		case '-':
			tokens = append(tokens, Token{Type: TokenMinus, Value: "-", Line: t.line})
		case '*':
			tokens = append(tokens, Token{Type: TokenStar, Value: "*", Line: t.line})
		case '/':
			tokens = append(tokens, Token{Type: TokenSlash, Value: "/", Line: t.line})
		}
		t.pos++
	}

	tokens = append(tokens, Token{Type: TokenEOF, Value: "", Line: t.line})
	return tokens
}

func isIdentStart(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '_' || c == '$'
}

func isIdentPart(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '_' || isDigit(c)
}

func isDigit(c byte) bool {
	return c >= '0' && c <= '9'
}

// StripCodeFences elimina bloques markdown ```...``` si el LLM envolvió el programa OpenUI Lang.
func StripCodeFences(input string) string {
	trimmed := strings.TrimSpace(input)
	if !strings.HasPrefix(trimmed, "```") {
		return input
	}
	lines := strings.Split(trimmed, "\n")
	if len(lines) == 0 {
		return input
	}
	lines = lines[1:]
	if len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) == "```" {
		lines = lines[:len(lines)-1]
	}
	return strings.Join(lines, "\n")
}

// Parser analiza y evalúa programas de OpenUI Lang.
type Parser struct {
	tokens        []Token
	pos           int
	depth         int  // profundidad de recursión actual
	tooDeep       bool // se superó maxParseDepth
	errors        []string
	bindings      map[string]any
	functionCalls map[string]func(args any) any
}

// NewParser crea un nuevo parser para el texto de OpenUI Lang dado.
func NewParser(input string) *Parser {
	tkr := &Tokenizer{input: StripCodeFences(input), line: 1}
	tokens := tkr.Tokenize()
	return &Parser{
		tokens:   tokens,
		pos:      0,
		errors:   make([]string, 0),
		bindings: make(map[string]any),
	}
}

// ActionCall representa una acción declarada sobre un componente (@Run, @Set, @Reset, ...).
type ActionCall struct {
	Name      string         `json:"name"`
	Tool      string         `json:"tool,omitempty"`
	Args      []any          `json:"args,omitempty"`
	NamedArgs map[string]any `json:"named_args,omitempty"`
}

// ParseResult es el resultado de parsear y evaluar un programa de OpenUI Lang.
type ParseResult struct {
	Root   *ElementNode   `json:"root"`
	Errors []string       `json:"errors,omitempty"`
	Meta   map[string]any `json:"meta,omitempty"`
}

// ElementNode es un nodo en el árbol de elementos generado por el parser.
type ElementNode struct {
	Type     string         `json:"type"`
	Props    map[string]any `json:"props"`
	Children []*ElementNode `json:"children,omitempty"`
	Actions  []ActionCall   `json:"actions,omitempty"`
	Partial  bool           `json:"partial,omitempty"`
	State    map[string]any `json:"state,omitempty"`
}

// Statement es una asignación en OpenUI Lang: identificador = expresión.
type Statement struct {
	Identifier string
	Expression *ExpressionNode
}

type namedArgNode struct {
	Key   string
	Value *ExpressionNode
}

// ExpressionNode representa cualquier expresión en OpenUI Lang.
type ExpressionNode struct {
	Type       string            `json:"type"`
	Value      any               `json:"value,omitempty"`
	Identifier string            `json:"identifier,omitempty"`
	Operator   string            `json:"operator,omitempty"`
	Left       *ExpressionNode   `json:"left,omitempty"`
	Right      *ExpressionNode   `json:"right,omitempty"`
	Call       string            `json:"call,omitempty"`
	CallArgs   []*ExpressionNode `json:"call_args,omitempty"`
	NamedArgs  []namedArgNode    `json:"-"`
}

const (
	maxInputBytes = 1 << 20 // 1 MiB de OpenUI Lang
	maxParseDepth = 500     // anidamiento máximo de expresiones
)

// Parse parsea y evalúa el texto de OpenUI Lang y retorna un ParseResult.
// Nunca entra en bucle infinito ni entra en pánico.
func Parse(input string) *ParseResult {
	if len(input) > maxInputBytes {
		return &ParseResult{Errors: []string{fmt.Sprintf("entrada demasiado grande: %d bytes (máximo %d)", len(input), maxInputBytes)}}
	}
	parser := NewParser(input)
	return parser.Parse()
}

// Parse analiza el programa y construye el árbol de elementos.
func (p *Parser) Parse() *ParseResult {
	result := &ParseResult{
		Errors: p.errors,
	}

	var statements []*Statement
	for p.pos < len(p.tokens) && p.tokens[p.pos].Type != TokenEOF {
		before := p.pos
		stmt := p.parseStatement()
		if stmt != nil {
			statements = append(statements, stmt)
			continue
		}
		// Garantizar progreso en entradas malformadas.
		if p.pos == before {
			p.pos++
		}
	}
	if p.tooDeep {
		result.Errors = append(result.Errors, fmt.Sprintf("anidamiento demasiado profundo (máximo %d niveles)", maxParseDepth))
	}

	elemTree, evalErrs := p.evaluateStatements(statements)
	result.Root = elemTree
	result.Errors = append(result.Errors, evalErrs...)
	if len(p.bindings) > 0 {
		stateCopy := make(map[string]any, len(p.bindings))
		for k, v := range p.bindings {
			stateCopy[k] = v
		}
		result.Meta = map[string]any{"state": stateCopy}
	}

	return result
}

// parseStatement analiza identificador = expresión.
func (p *Parser) parseStatement() *Statement {
	if p.pos+1 >= len(p.tokens) {
		return nil
	}
	if p.tokens[p.pos].Type != TokenIdent || p.tokens[p.pos+1].Type != TokenAssign {
		return nil
	}

	ident := p.tokens[p.pos].Value
	assignLine := p.tokens[p.pos+1].Line
	p.pos += 2 // consumir ident y '='

	// Si el '=' está al final de la línea y la línea siguiente ya empieza otra asignación,
	// dejamos Expression nil para no devorar la siguiente statement.
	if p.pos < len(p.tokens) && p.tokens[p.pos].Type != TokenEOF {
		next := p.tokens[p.pos]
		if next.Line > assignLine && p.pos+1 < len(p.tokens) &&
			next.Type == TokenIdent && p.tokens[p.pos+1].Type == TokenAssign {
			return &Statement{Identifier: ident, Expression: nil}
		}
	}

	expr := p.parseExpression()
	return &Statement{
		Identifier: ident,
		Expression: expr,
	}
}

const (
	precLowest = 0
	precAdd    = 6
	precMul    = 7
)

func infixPrecedence(tt TokenType) int {
	switch tt {
	case TokenPlus, TokenMinus:
		return precAdd
	case TokenStar, TokenSlash:
		return precMul
	default:
		return precLowest
	}
}

// parseExpression usa Pratt parsing limitado estrictamente a operadores infijos aritméticos.
func (p *Parser) parseExpression(precedence ...int) *ExpressionNode {
	p.depth++
	defer func() { p.depth-- }()
	if p.depth > maxParseDepth {
		p.tooDeep = true
		p.pos = len(p.tokens)
		return nil
	}

	minPrec := precLowest
	if len(precedence) > 0 {
		minPrec = precedence[0]
	}

	left := p.parsePrimary()
	if left == nil {
		return nil
	}

	for p.pos < len(p.tokens) {
		currentTok := p.tokens[p.pos]
		if currentTok.Type == TokenEOF {
			break
		}
		prec := infixPrecedence(currentTok.Type)
		if prec == precLowest || prec <= minPrec {
			break
		}

		p.pos++ // consumir operador
		right := p.parseExpression(prec)
		left = &ExpressionNode{
			Type:     "BinOp",
			Operator: currentTok.Value,
			Left:     left,
			Right:    right,
		}
	}

	return left
}

func (p *Parser) parsePrimary() *ExpressionNode {
	if p.pos >= len(p.tokens) {
		return nil
	}

	tok := p.tokens[p.pos]
	switch tok.Type {
	case TokenNum:
		p.pos++
		num, _ := strconv.ParseFloat(tok.Value, 64)
		return &ExpressionNode{Type: "Num", Value: num}

	case TokenMinus:
		// Operador unario negativo: -5
		p.pos++
		right := p.parseExpression(precMul)
		if right == nil {
			return nil
		}
		return &ExpressionNode{
			Type:     "BinOp",
			Operator: "-",
			Left:     &ExpressionNode{Type: "Num", Value: 0.0},
			Right:    right,
		}

	case TokenStr:
		p.pos++
		return &ExpressionNode{Type: "Str", Value: tok.Value}

	case TokenLBrack:
		return p.parseList()

	case TokenLBrace:
		return p.parseObject()

	case TokenAt:
		return p.parseAction()

	case TokenIdent:
		p.pos++
		name := tok.Value

		// Cadena de acceso con punto: a.b.c o ns.Tool(...)
		for p.pos+1 < len(p.tokens) && p.tokens[p.pos].Type == TokenDot && p.tokens[p.pos+1].Type == TokenIdent {
			name += "." + p.tokens[p.pos+1].Value
			p.pos += 2
		}

		// Llamada a componente: Ident(arg1, arg2, ...)
		if p.pos < len(p.tokens) && p.tokens[p.pos].Type == TokenLPar {
			posArgs, namedArgs := p.parseCallArgs()
			return &ExpressionNode{
				Type:       "Call",
				Identifier: name,
				CallArgs:   posArgs,
				NamedArgs:  namedArgs,
			}
		}

		if strings.HasPrefix(name, "$") {
			return &ExpressionNode{Type: "StateRef", Identifier: name}
		}
		switch name {
		case "true":
			return &ExpressionNode{Type: "Bool", Value: true}
		case "false":
			return &ExpressionNode{Type: "Bool", Value: false}
		case "null":
			return &ExpressionNode{Type: "Null", Value: nil}
		}
		if strings.Contains(name, ".") {
			return &ExpressionNode{Type: "Member", Identifier: name}
		}
		return &ExpressionNode{Type: "Ref", Identifier: name}

	case TokenLPar:
		p.pos++ // consumir "("
		expr := p.parseExpression()
		if p.pos < len(p.tokens) && p.tokens[p.pos].Type == TokenRPar {
			p.pos++ // consumir ")"
		}
		return expr

	default:
		p.pos++
		return nil
	}
}

func (p *Parser) parseList() *ExpressionNode {
	p.depth++
	defer func() { p.depth-- }()
	if p.depth > maxParseDepth {
		p.tooDeep = true
		p.pos = len(p.tokens)
		return nil
	}

	p.pos++ // consumir "["
	var items []*ExpressionNode
	for p.pos < len(p.tokens) && p.tokens[p.pos].Type != TokenEOF && p.tokens[p.pos].Type != TokenRBrack {
		if p.tokens[p.pos].Type == TokenComma {
			p.pos++
			continue
		}
		before := p.pos
		item := p.parseExpression()
		if item != nil {
			items = append(items, item)
		} else if p.pos == before {
			p.pos++
		}
	}
	if p.pos < len(p.tokens) && p.tokens[p.pos].Type == TokenRBrack {
		p.pos++ // consumir "]"
	}
	return &ExpressionNode{Type: "List", CallArgs: items}
}

func (p *Parser) parseObject() *ExpressionNode {
	p.depth++
	defer func() { p.depth-- }()
	if p.depth > maxParseDepth {
		p.tooDeep = true
		p.pos = len(p.tokens)
		return nil
	}

	p.pos++ // consumir "{"
	var entries []namedArgNode
	for p.pos < len(p.tokens) && p.tokens[p.pos].Type != TokenEOF && p.tokens[p.pos].Type != TokenRBrace {
		if p.tokens[p.pos].Type == TokenComma {
			p.pos++
			continue
		}
		if (p.tokens[p.pos].Type == TokenIdent || p.tokens[p.pos].Type == TokenStr) &&
			p.pos+1 < len(p.tokens) && p.tokens[p.pos+1].Type == TokenColon {
			key := p.tokens[p.pos].Value
			p.pos += 2
			val := p.parseExpression()
			entries = append(entries, namedArgNode{Key: key, Value: val})
			continue
		}
		p.pos++
	}
	if p.pos < len(p.tokens) && p.tokens[p.pos].Type == TokenRBrace {
		p.pos++ // consumir "}"
	}
	return &ExpressionNode{Type: "Object", NamedArgs: entries}
}

func (p *Parser) parseAction() *ExpressionNode {
	p.pos++ // consumir "@"
	if p.pos >= len(p.tokens) || p.tokens[p.pos].Type != TokenIdent {
		return nil
	}
	actionName := "@" + p.tokens[p.pos].Value
	p.pos++

	var posArgs []*ExpressionNode
	var namedArgs []namedArgNode
	if p.pos < len(p.tokens) && p.tokens[p.pos].Type == TokenLPar {
		posArgs, namedArgs = p.parseCallArgs()
	}
	return &ExpressionNode{
		Type:      "Action",
		Call:      actionName,
		CallArgs:  posArgs,
		NamedArgs: namedArgs,
	}
}

func (p *Parser) parseCallArgs() ([]*ExpressionNode, []namedArgNode) {
	p.depth++
	defer func() { p.depth-- }()
	if p.depth > maxParseDepth {
		p.tooDeep = true
		p.pos = len(p.tokens)
		return nil, nil
	}

	p.pos++ // consumir "("
	var posArgs []*ExpressionNode
	var namedArgs []namedArgNode

	for p.pos < len(p.tokens) && p.tokens[p.pos].Type != TokenEOF && p.tokens[p.pos].Type != TokenRPar {
		if p.tokens[p.pos].Type == TokenComma {
			p.pos++
			continue
		}
		if p.tokens[p.pos].Type == TokenIdent &&
			p.pos+1 < len(p.tokens) && p.tokens[p.pos+1].Type == TokenColon {
			key := p.tokens[p.pos].Value
			p.pos += 2
			val := p.parseExpression()
			namedArgs = append(namedArgs, namedArgNode{Key: key, Value: val})
			continue
		}
		before := p.pos
		arg := p.parseExpression()
		if arg != nil {
			posArgs = append(posArgs, arg)
		} else if p.pos == before {
			p.pos++
		}
	}
	if p.pos < len(p.tokens) && p.tokens[p.pos].Type == TokenRPar {
		p.pos++ // consumir ")"
	}
	return posArgs, namedArgs
}

type evalContext struct {
	defs       map[string]*Statement
	evaluating map[string]bool
}

// evaluateStatements resuelve primero variables reactivas ($var) y luego evalúa
// desde el entry point ('root' o primera statement no-$), soportando forward references.
func (p *Parser) evaluateStatements(statements []*Statement) (*ElementNode, []string) {
	var errs []string
	defs := make(map[string]*Statement)
	var firstNonVar string

	for _, stmt := range statements {
		if stmt.Identifier == "" {
			continue
		}
		if strings.HasPrefix(stmt.Identifier, "$") {
			if stmt.Expression != nil {
				val, err := p.evalScalar(stmt.Expression, &evalContext{defs: defs, evaluating: map[string]bool{}})
				if err != nil {
					errs = append(errs, fmt.Sprintf("error evaluando %s: %v", stmt.Identifier, err))
				} else {
					varKey := strings.TrimPrefix(stmt.Identifier, "$")
					p.bindings[varKey] = val
					p.bindings[stmt.Identifier] = val
				}
			}
			continue
		}
		defs[stmt.Identifier] = stmt
		if firstNonVar == "" {
			firstNonVar = stmt.Identifier
		}
	}

	entryID := firstNonVar
	if _, ok := defs["root"]; ok {
		entryID = "root"
	}
	if entryID == "" {
		return nil, errs
	}

	ec := &evalContext{
		defs:       defs,
		evaluating: make(map[string]bool),
	}
	root, err := p.evaluateExpression(defs[entryID].Expression, ec)
	if err != nil {
		errs = append(errs, fmt.Sprintf("error evaluando %s: %v", entryID, err))
		return nil, errs
	}
	return root, errs
}

func (p *Parser) evaluateExpression(expr *ExpressionNode, ec *evalContext) (*ElementNode, error) {
	if expr == nil {
		return nil, errors.New("expresión nula")
	}

	switch expr.Type {
	case "Num":
		return &ElementNode{
			Type:  "element",
			Props: map[string]any{"text": fmt.Sprintf("%g", expr.Value)},
		}, nil

	case "Str":
		return &ElementNode{
			Type:  "element",
			Props: map[string]any{"text": expr.Value},
		}, nil

	case "Bool":
		return &ElementNode{
			Type:  "element",
			Props: map[string]any{"text": fmt.Sprintf("%v", expr.Value), "value": expr.Value},
		}, nil

	case "Null":
		return &ElementNode{
			Type:  "element",
			Props: map[string]any{"text": "", "value": nil},
		}, nil

	case "Member":
		return &ElementNode{
			Type:  "element",
			Props: map[string]any{"binding": expr.Identifier, "text": expr.Identifier},
		}, nil

	case "StateRef":
		key := strings.TrimPrefix(expr.Identifier, "$")
		if val, ok := p.bindings[key]; ok {
			node := p.evaluateExpressionByValue(val)
			node.Props["state_ref"] = expr.Identifier
			return node, nil
		}
		if val, ok := p.bindings[expr.Identifier]; ok {
			node := p.evaluateExpressionByValue(val)
			node.Props["state_ref"] = expr.Identifier
			return node, nil
		}
		return &ElementNode{
			Type:  "element",
			Props: map[string]any{"text": fmt.Sprintf("%s (undefined)", expr.Identifier), "state_ref": expr.Identifier},
		}, nil

	case "Ref":
		if expr.Identifier == "" {
			return nil, errors.New("referencia vacía")
		}
		if stmt, ok := ec.defs[expr.Identifier]; ok {
			if ec.evaluating[expr.Identifier] {
				return nil, fmt.Errorf("referencia circular en %s", expr.Identifier)
			}
			ec.evaluating[expr.Identifier] = true
			defer delete(ec.evaluating, expr.Identifier)
			return p.evaluateExpression(stmt.Expression, ec)
		}
		if val, ok := p.bindings[expr.Identifier]; ok {
			return p.evaluateExpressionByValue(val), nil
		}
		return &ElementNode{
			Type:  "element",
			Props: map[string]any{"name": expr.Identifier},
		}, nil

	case "List":
		node := &ElementNode{
			Type:  "List",
			Props: map[string]any{},
		}
		for _, item := range expr.CallArgs {
			child, err := p.evaluateExpression(item, ec)
			if err != nil {
				return nil, err
			}
			if child != nil {
				node.Children = append(node.Children, child)
			}
		}
		return node, nil

	case "Object":
		props := make(map[string]any, len(expr.NamedArgs))
		for _, entry := range expr.NamedArgs {
			val, err := p.evalScalar(entry.Value, ec)
			if err != nil {
				return nil, err
			}
			props[entry.Key] = val
		}
		return &ElementNode{
			Type:  "Object",
			Props: props,
		}, nil

	case "Action":
		act, err := p.evalActionCall(expr, ec)
		if err != nil {
			return nil, err
		}
		return &ElementNode{
			Type:    "Action",
			Props:   map[string]any{"action": act.Name, "tool": act.Tool},
			Actions: []ActionCall{act},
		}, nil

	case "Call":
		return p.evalComponentCall(expr, ec)

	case "BinOp":
		return p.evalBinOp(expr, ec)

	default:
		return &ElementNode{
			Type:  "element",
			Props: map[string]any{"text": fmt.Sprintf("%v", expr)},
		}, nil
	}
}

func (p *Parser) evalComponentCall(expr *ExpressionNode, ec *evalContext) (*ElementNode, error) {
	node := &ElementNode{
		Type:  expr.Identifier,
		Props: map[string]any{},
	}
	var scalarArgs []any

	for _, arg := range expr.CallArgs {
		if arg == nil {
			continue
		}
		switch arg.Type {
		case "Action":
			act, err := p.evalActionCall(arg, ec)
			if err != nil {
				return nil, err
			}
			node.Actions = append(node.Actions, act)
		case "List":
			var scalarItems []any
			for _, item := range arg.CallArgs {
				if isComponentLikeExpr(item, ec) {
					child, err := p.evaluateExpression(item, ec)
					if err != nil {
						return nil, err
					}
					if child != nil {
						node.Children = append(node.Children, child)
					}
				} else {
					val, err := p.evalScalar(item, ec)
					if err != nil {
						return nil, err
					}
					scalarItems = append(scalarItems, val)
				}
			}
			if len(scalarItems) > 0 {
				node.Props["items"] = scalarItems
			}
		default:
			if isComponentLikeExpr(arg, ec) {
				child, err := p.evaluateExpression(arg, ec)
				if err != nil {
					return nil, err
				}
				if child != nil {
					if child.Type == "Action" && len(child.Actions) > 0 {
						node.Actions = append(node.Actions, child.Actions...)
					} else {
						node.Children = append(node.Children, child)
					}
				}
			} else {
				val, err := p.evalScalar(arg, ec)
				if err != nil {
					return nil, err
				}
				scalarArgs = append(scalarArgs, val)
				if _, hasText := node.Props["text"]; !hasText {
					if s, ok := val.(string); ok {
						node.Props["text"] = s
					}
				}
			}
		}
	}

	if len(scalarArgs) > 0 {
		node.Props["args"] = scalarArgs
	}
	for _, na := range expr.NamedArgs {
		if na.Value != nil && na.Value.Type == "Action" {
			act, err := p.evalActionCall(na.Value, ec)
			if err != nil {
				return nil, err
			}
			node.Actions = append(node.Actions, act)
			continue
		}
		val, err := p.evalScalar(na.Value, ec)
		if err != nil {
			return nil, err
		}
		if el, ok := val.(*ElementNode); ok && el != nil && el.Type == "Action" && len(el.Actions) > 0 {
			node.Actions = append(node.Actions, el.Actions...)
			continue
		}
		if na.Value != nil && na.Value.Type == "StateRef" {
			if node.State == nil {
				node.State = make(map[string]any)
			}
			node.State[na.Key] = na.Value.Identifier
		}
		node.Props[na.Key] = val
	}

	return node, nil
}

func isComponentLikeExpr(expr *ExpressionNode, ec *evalContext) bool {
	if expr == nil {
		return false
	}
	switch expr.Type {
	case "Call":
		return true
	case "Ref":
		_, isStmt := ec.defs[expr.Identifier]
		return isStmt
	default:
		return false
	}
}

func (p *Parser) evalActionCall(expr *ExpressionNode, ec *evalContext) (ActionCall, error) {
	act := ActionCall{
		Name: expr.Call,
	}
	for i, arg := range expr.CallArgs {
		if i == 0 && (act.Name == "@Set" || act.Name == "@Reset") && arg != nil && arg.Type == "StateRef" {
			act.Args = append(act.Args, arg.Identifier)
			continue
		}
		val, err := p.evalScalar(arg, ec)
		if err != nil {
			return ActionCall{}, err
		}
		act.Args = append(act.Args, val)
	}
	if len(expr.NamedArgs) > 0 {
		act.NamedArgs = make(map[string]any, len(expr.NamedArgs))
		for _, na := range expr.NamedArgs {
			val, err := p.evalScalar(na.Value, ec)
			if err != nil {
				return ActionCall{}, err
			}
			act.NamedArgs[na.Key] = val
		}
	}
	if act.Name == "@Run" && len(act.Args) > 0 {
		if toolName, ok := act.Args[0].(string); ok {
			act.Tool = toolName
		}
	}
	return act, nil
}

func (p *Parser) evalScalar(expr *ExpressionNode, ec *evalContext) (any, error) {
	if expr == nil {
		return nil, nil
	}
	switch expr.Type {
	case "Num", "Str", "Bool", "Null":
		return expr.Value, nil
	case "StateRef":
		key := strings.TrimPrefix(expr.Identifier, "$")
		if val, ok := p.bindings[key]; ok {
			return val, nil
		}
		if val, ok := p.bindings[expr.Identifier]; ok {
			return val, nil
		}
		return expr.Identifier, nil
	case "Member":
		return expr.Identifier, nil
	case "Ref":
		if stmt, ok := ec.defs[expr.Identifier]; ok {
			if ec.evaluating[expr.Identifier] {
				return nil, fmt.Errorf("referencia circular en %s", expr.Identifier)
			}
			ec.evaluating[expr.Identifier] = true
			defer delete(ec.evaluating, expr.Identifier)
			return p.evalScalar(stmt.Expression, ec)
		}
		if val, ok := p.bindings[expr.Identifier]; ok {
			return val, nil
		}
		return expr.Identifier, nil
	case "Object":
		out := make(map[string]any, len(expr.NamedArgs))
		for _, na := range expr.NamedArgs {
			val, err := p.evalScalar(na.Value, ec)
			if err != nil {
				return nil, err
			}
			out[na.Key] = val
		}
		return out, nil
	case "List":
		out := make([]any, 0, len(expr.CallArgs))
		for _, item := range expr.CallArgs {
			val, err := p.evalScalar(item, ec)
			if err != nil {
				return nil, err
			}
			out = append(out, val)
		}
		return out, nil
	case "BinOp":
		node, err := p.evalBinOp(expr, ec)
		if err != nil {
			return nil, err
		}
		if v, ok := node.Props["value"]; ok {
			return v, nil
		}
		return node.Props["text"], nil
	default:
		node, err := p.evaluateExpression(expr, ec)
		if err != nil {
			return nil, err
		}
		return node, nil
	}
}

func (p *Parser) evalBinOp(expr *ExpressionNode, ec *evalContext) (*ElementNode, error) {
	lv, err := p.evalScalar(expr.Left, ec)
	if err != nil {
		return nil, err
	}
	rv, err := p.evalScalar(expr.Right, ec)
	if err != nil {
		return nil, err
	}

	lf, lNum := toFloat(lv)
	rf, rNum := toFloat(rv)
	if lNum && rNum {
		var res float64
		switch expr.Operator {
		case "+":
			res = lf + rf
		case "-":
			res = lf - rf
		case "*":
			res = lf * rf
		case "/":
			if rf == 0 {
				return nil, errors.New("división por cero")
			}
			res = lf / rf
		}
		return &ElementNode{
			Type:  "element",
			Props: map[string]any{"text": fmt.Sprintf("%g", res), "value": res},
		}, nil
	}

	if expr.Operator == "+" {
		text := fmt.Sprintf("%v%v", lv, rv)
		return &ElementNode{
			Type:  "element",
			Props: map[string]any{"text": text, "value": text},
		}, nil
	}

	return p.evaluateExpressionByValue(lv), nil
}

func toFloat(v any) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	default:
		return 0, false
	}
}

func (p *Parser) evaluateExpressionByValue(val any) *ElementNode {
	switch v := val.(type) {
	case string:
		return &ElementNode{
			Type:  "element",
			Props: map[string]any{"text": v},
		}
	case float64:
		return &ElementNode{
			Type:  "element",
			Props: map[string]any{"text": fmt.Sprintf("%g", v), "value": v},
		}
	case int:
		return &ElementNode{
			Type:  "element",
			Props: map[string]any{"text": fmt.Sprintf("%d", v), "value": float64(v)},
		}
	case bool:
		return &ElementNode{
			Type:  "element",
			Props: map[string]any{"text": fmt.Sprintf("%v", v), "value": v},
		}
	default:
		return &ElementNode{
			Type:  "element",
			Props: map[string]any{"text": fmt.Sprintf("%v", val)},
		}
	}
}
