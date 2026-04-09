package script

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"
)

// ---------------------------------------------------------------------------
// Token types
// ---------------------------------------------------------------------------

type tokenKind int

const (
	tokNumber tokenKind = iota
	tokString
	tokBool
	tokDocAccess  // doc['field'].value
	tokParamAccess // params.name
	tokIdent
	tokOperator
	tokLParen
	tokRParen
	tokEOF
)

type token struct {
	kind  tokenKind
	value string // raw text
}

// ---------------------------------------------------------------------------
// Lexer
// ---------------------------------------------------------------------------

type lexer struct {
	src []rune
	pos int
}

func newLexer(src string) *lexer {
	return &lexer{src: []rune(src)}
}

func (l *lexer) peek() rune {
	if l.pos >= len(l.src) {
		return 0
	}
	return l.src[l.pos]
}

func (l *lexer) advance() rune {
	ch := l.src[l.pos]
	l.pos++
	return ch
}

func (l *lexer) skipWhitespace() {
	for l.pos < len(l.src) && unicode.IsSpace(l.src[l.pos]) {
		l.pos++
	}
}

func (l *lexer) nextToken() (token, error) {
	l.skipWhitespace()
	if l.pos >= len(l.src) {
		return token{kind: tokEOF}, nil
	}

	ch := l.peek()

	// Numbers
	if unicode.IsDigit(ch) || (ch == '-' && l.pos+1 < len(l.src) && unicode.IsDigit(l.src[l.pos+1])) {
		return l.readNumber()
	}

	// Single-quoted strings
	if ch == '\'' {
		return l.readString()
	}

	// Parentheses
	if ch == '(' {
		l.advance()
		return token{kind: tokLParen, value: "("}, nil
	}
	if ch == ')' {
		l.advance()
		return token{kind: tokRParen, value: ")"}, nil
	}

	// Two-character operators: >=, <=, ==, !=, &&, ||
	if l.pos+1 < len(l.src) {
		two := string(l.src[l.pos : l.pos+2])
		switch two {
		case ">=", "<=", "==", "!=", "&&", "||":
			l.pos += 2
			return token{kind: tokOperator, value: two}, nil
		}
	}

	// Single-character operators
	switch ch {
	case '>', '<', '+', '-', '*', '/', '!':
		l.advance()
		return token{kind: tokOperator, value: string(ch)}, nil
	}

	// Identifiers / keywords: doc, params, true, false
	if unicode.IsLetter(ch) || ch == '_' {
		return l.readIdent()
	}

	return token{}, fmt.Errorf("unexpected character %q at position %d", ch, l.pos)
}

func (l *lexer) readNumber() (token, error) {
	start := l.pos
	if l.peek() == '-' {
		l.advance()
	}
	for l.pos < len(l.src) && (unicode.IsDigit(l.src[l.pos]) || l.src[l.pos] == '.') {
		l.advance()
	}
	return token{kind: tokNumber, value: string(l.src[start:l.pos])}, nil
}

func (l *lexer) readString() (token, error) {
	l.advance() // consume opening '
	start := l.pos
	for l.pos < len(l.src) && l.src[l.pos] != '\'' {
		l.pos++
	}
	if l.pos >= len(l.src) {
		return token{}, fmt.Errorf("unterminated string literal")
	}
	s := string(l.src[start:l.pos])
	l.advance() // consume closing '
	return token{kind: tokString, value: s}, nil
}

func (l *lexer) readIdent() (token, error) {
	start := l.pos
	for l.pos < len(l.src) && (unicode.IsLetter(l.src[l.pos]) || unicode.IsDigit(l.src[l.pos]) || l.src[l.pos] == '_') {
		l.pos++
	}
	word := string(l.src[start:l.pos])

	// Check for doc['field'].value pattern
	if word == "doc" {
		tok, err := l.tryReadDocAccess()
		if err != nil {
			return token{}, err
		}
		if tok != nil {
			return *tok, nil
		}
	}

	// Check for params.name pattern
	if word == "params" {
		tok, err := l.tryReadParamAccess()
		if err != nil {
			return token{}, err
		}
		if tok != nil {
			return *tok, nil
		}
	}

	// Booleans
	if word == "true" || word == "false" {
		return token{kind: tokBool, value: word}, nil
	}

	return token{kind: tokIdent, value: word}, nil
}

// tryReadDocAccess tries to consume ['field'].value after "doc".
// Returns nil token if pattern doesn't match (caller falls back to plain ident).
func (l *lexer) tryReadDocAccess() (*token, error) {
	saved := l.pos
	l.skipWhitespace()

	// Expect [
	if l.pos >= len(l.src) || l.src[l.pos] != '[' {
		l.pos = saved
		return nil, nil
	}
	l.pos++ // consume [

	// Expect '
	l.skipWhitespace()
	if l.pos >= len(l.src) || l.src[l.pos] != '\'' {
		l.pos = saved
		return nil, nil
	}
	l.pos++ // consume '

	// Read field name
	fieldStart := l.pos
	for l.pos < len(l.src) && l.src[l.pos] != '\'' {
		l.pos++
	}
	if l.pos >= len(l.src) {
		return nil, fmt.Errorf("unterminated field name in doc access")
	}
	fieldName := string(l.src[fieldStart:l.pos])
	l.pos++ // consume closing '

	// Expect ]
	l.skipWhitespace()
	if l.pos >= len(l.src) || l.src[l.pos] != ']' {
		l.pos = saved
		return nil, nil
	}
	l.pos++ // consume ]

	// Expect .value
	l.skipWhitespace()
	rest := string(l.src[l.pos:])
	if !strings.HasPrefix(rest, ".value") {
		l.pos = saved
		return nil, nil
	}
	l.pos += len(".value")

	return &token{kind: tokDocAccess, value: fieldName}, nil
}

// tryReadParamAccess tries to consume .name after "params".
func (l *lexer) tryReadParamAccess() (*token, error) {
	saved := l.pos
	l.skipWhitespace()

	if l.pos >= len(l.src) || l.src[l.pos] != '.' {
		l.pos = saved
		return nil, nil
	}
	l.pos++ // consume .

	if l.pos >= len(l.src) || (!unicode.IsLetter(l.src[l.pos]) && l.src[l.pos] != '_') {
		l.pos = saved
		return nil, nil
	}

	nameStart := l.pos
	for l.pos < len(l.src) && (unicode.IsLetter(l.src[l.pos]) || unicode.IsDigit(l.src[l.pos]) || l.src[l.pos] == '_') {
		l.pos++
	}
	name := string(l.src[nameStart:l.pos])

	return &token{kind: tokParamAccess, value: name}, nil
}

// tokenize converts the full expression into a token slice.
func tokenize(expr string) ([]token, error) {
	l := newLexer(expr)
	var tokens []token
	for {
		tok, err := l.nextToken()
		if err != nil {
			return nil, err
		}
		tokens = append(tokens, tok)
		if tok.kind == tokEOF {
			break
		}
	}
	return tokens, nil
}

// ---------------------------------------------------------------------------
// AST nodes
// ---------------------------------------------------------------------------

// Node is the interface implemented by all AST nodes.
type Node interface {
	nodeMarker()
}

// LiteralNode holds a constant value (number, string, bool).
type LiteralNode struct{ Value interface{} }

func (LiteralNode) nodeMarker() {}

// DocAccessNode represents doc['field'].value.
type DocAccessNode struct{ FieldName string }

func (DocAccessNode) nodeMarker() {}

// ParamAccessNode represents params.name.
type ParamAccessNode struct{ ParamName string }

func (ParamAccessNode) nodeMarker() {}

// BinaryNode represents a binary operation.
type BinaryNode struct {
	Left, Right Node
	Op          string
}

func (BinaryNode) nodeMarker() {}

// UnaryNode represents a unary operation (only ! is supported).
type UnaryNode struct {
	Op      string
	Operand Node
}

func (UnaryNode) nodeMarker() {}

// ---------------------------------------------------------------------------
// Parser
// ---------------------------------------------------------------------------

type parser struct {
	tokens []token
	pos    int
}

func newParser(tokens []token) *parser {
	return &parser{tokens: tokens}
}

func (p *parser) peek() token {
	if p.pos >= len(p.tokens) {
		return token{kind: tokEOF}
	}
	return p.tokens[p.pos]
}

func (p *parser) consume() token {
	tok := p.tokens[p.pos]
	p.pos++
	return tok
}

// parseExpr is the top-level rule.
func (p *parser) parseExpr() (Node, error) {
	return p.parseOr()
}

// or_expr = and_expr ("||" and_expr)*
func (p *parser) parseOr() (Node, error) {
	left, err := p.parseAnd()
	if err != nil {
		return nil, err
	}
	for p.peek().kind == tokOperator && p.peek().value == "||" {
		p.consume()
		right, err := p.parseAnd()
		if err != nil {
			return nil, err
		}
		left = BinaryNode{Left: left, Right: right, Op: "||"}
	}
	return left, nil
}

// and_expr = compare ("&&" compare)*
func (p *parser) parseAnd() (Node, error) {
	left, err := p.parseCompare()
	if err != nil {
		return nil, err
	}
	for p.peek().kind == tokOperator && p.peek().value == "&&" {
		p.consume()
		right, err := p.parseCompare()
		if err != nil {
			return nil, err
		}
		left = BinaryNode{Left: left, Right: right, Op: "&&"}
	}
	return left, nil
}

// compare = additive ((">" | "<" | ">=" | "<=" | "==" | "!=") additive)?
func (p *parser) parseCompare() (Node, error) {
	left, err := p.parseAdditive()
	if err != nil {
		return nil, err
	}
	if p.peek().kind == tokOperator {
		switch p.peek().value {
		case ">", "<", ">=", "<=", "==", "!=":
			op := p.consume().value
			right, err := p.parseAdditive()
			if err != nil {
				return nil, err
			}
			return BinaryNode{Left: left, Right: right, Op: op}, nil
		}
	}
	return left, nil
}

// additive = multiply (("+" | "-") multiply)*
func (p *parser) parseAdditive() (Node, error) {
	left, err := p.parseMultiply()
	if err != nil {
		return nil, err
	}
	for p.peek().kind == tokOperator && (p.peek().value == "+" || p.peek().value == "-") {
		op := p.consume().value
		right, err := p.parseMultiply()
		if err != nil {
			return nil, err
		}
		left = BinaryNode{Left: left, Right: right, Op: op}
	}
	return left, nil
}

// multiply = unary (("*" | "/") unary)*
func (p *parser) parseMultiply() (Node, error) {
	left, err := p.parseUnary()
	if err != nil {
		return nil, err
	}
	for p.peek().kind == tokOperator && (p.peek().value == "*" || p.peek().value == "/") {
		op := p.consume().value
		right, err := p.parseUnary()
		if err != nil {
			return nil, err
		}
		left = BinaryNode{Left: left, Right: right, Op: op}
	}
	return left, nil
}

// unary = "!" unary | primary
func (p *parser) parseUnary() (Node, error) {
	if p.peek().kind == tokOperator && p.peek().value == "!" {
		p.consume()
		operand, err := p.parseUnary()
		if err != nil {
			return nil, err
		}
		return UnaryNode{Op: "!", Operand: operand}, nil
	}
	return p.parsePrimary()
}

// primary = NUMBER | STRING | BOOL | doc_access | param_access | "(" expr ")"
func (p *parser) parsePrimary() (Node, error) {
	tok := p.peek()
	switch tok.kind {
	case tokNumber:
		p.consume()
		f, err := strconv.ParseFloat(tok.value, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid number %q: %w", tok.value, err)
		}
		return LiteralNode{Value: f}, nil

	case tokString:
		p.consume()
		return LiteralNode{Value: tok.value}, nil

	case tokBool:
		p.consume()
		return LiteralNode{Value: tok.value == "true"}, nil

	case tokDocAccess:
		p.consume()
		return DocAccessNode{FieldName: tok.value}, nil

	case tokParamAccess:
		p.consume()
		return ParamAccessNode{ParamName: tok.value}, nil

	case tokLParen:
		p.consume() // consume (
		node, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		if p.peek().kind != tokRParen {
			return nil, fmt.Errorf("expected closing ')'")
		}
		p.consume() // consume )
		return node, nil

	case tokEOF:
		return nil, fmt.Errorf("unexpected end of expression")

	default:
		return nil, fmt.Errorf("unexpected token %q", tok.value)
	}
}

// Parse tokenizes and parses an expression string, returning the root AST node.
func Parse(expr string) (Node, error) {
	tokens, err := tokenize(expr)
	if err != nil {
		return nil, err
	}
	p := newParser(tokens)
	node, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if p.peek().kind != tokEOF {
		return nil, fmt.Errorf("unexpected token %q after expression", p.peek().value)
	}
	return node, nil
}
