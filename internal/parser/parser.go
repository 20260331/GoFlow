package parser

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"github.com/goflow/goflow/internal/ast"
	"github.com/goflow/goflow/internal/core"
)

type tokenKind int

const (
	tokEOF tokenKind = iota
	tokIdent
	tokVariable
	tokString
	tokNumber
	tokLBrace
	tokRBrace
	tokLParen
	tokRParen
	tokComma
	tokColon
	tokAssign
	tokOperator
)

type token struct {
	kind tokenKind
	text string
	line int
	col  int
}

type lexer struct {
	source []rune
	pos    int
	line   int
	col    int
}

func newLexer(source string) *lexer { return &lexer{source: []rune(source), line: 1, col: 1} }

func (l *lexer) next() token {
	for l.pos < len(l.source) {
		r := l.source[l.pos]
		if unicode.IsSpace(r) {
			l.advance()
			continue
		}
		if r == '/' && l.pos+1 < len(l.source) && l.source[l.pos+1] == '/' {
			for l.pos < len(l.source) && l.source[l.pos] != '\n' {
				l.advance()
			}
			continue
		}
		line, col := l.line, l.col
		switch r {
		case '{':
			l.advance()
			return token{tokLBrace, "{", line, col}
		case '}':
			l.advance()
			return token{tokRBrace, "}", line, col}
		case '(':
			l.advance()
			return token{tokLParen, "(", line, col}
		case ')':
			l.advance()
			return token{tokRParen, ")", line, col}
		case ',':
			l.advance()
			return token{tokComma, ",", line, col}
		case ':':
			l.advance()
			return token{tokColon, ":", line, col}
		case '=':
			l.advance()
			if l.match('=') {
				return token{tokOperator, "==", line, col}
			}
			return token{tokAssign, "=", line, col}
		case '!':
			l.advance()
			if l.match('=') {
				return token{tokOperator, "!=", line, col}
			}
			return token{tokOperator, "!", line, col}
		case '>':
			l.advance()
			if l.match('=') {
				return token{tokOperator, ">=", line, col}
			}
			return token{tokOperator, ">", line, col}
		case '<':
			l.advance()
			if l.match('=') {
				return token{tokOperator, "<=", line, col}
			}
			return token{tokOperator, "<", line, col}
		case '+', '-', '*', '/':
			l.advance()
			return token{tokOperator, string(r), line, col}
		case '&':
			l.advance()
			if l.match('&') {
				return token{tokOperator, "AND", line, col}
			}
		case '|':
			l.advance()
			if l.match('|') {
				return token{tokOperator, "OR", line, col}
			}
		case '$':
			l.advance()
			start := l.pos
			for l.pos < len(l.source) && (unicode.IsLetter(l.source[l.pos]) || unicode.IsDigit(l.source[l.pos]) || l.source[l.pos] == '_' || l.source[l.pos] == '.') {
				l.advance()
			}
			if start == l.pos {
				return token{tokVariable, "$", line, col}
			}
			return token{tokVariable, string(l.source[start:l.pos]), line, col}
		case '"':
			return l.stringToken(line, col)
		}
		if unicode.IsLetter(r) || r == '_' {
			start := l.pos
			for l.pos < len(l.source) && (unicode.IsLetter(l.source[l.pos]) || unicode.IsDigit(l.source[l.pos]) || l.source[l.pos] == '_' || l.source[l.pos] == '-') {
				l.advance()
			}
			return token{tokIdent, string(l.source[start:l.pos]), line, col}
		}
		if unicode.IsDigit(r) {
			start := l.pos
			for l.pos < len(l.source) && (unicode.IsDigit(l.source[l.pos]) || l.source[l.pos] == '.') {
				l.advance()
			}
			return token{tokNumber, string(l.source[start:l.pos]), line, col}
		}
		l.advance()
		return token{tokOperator, string(r), line, col}
	}
	return token{kind: tokEOF, line: l.line, col: l.col}
}

func (l *lexer) advance() {
	if l.source[l.pos] == '\n' {
		l.line++
		l.col = 1
	} else {
		l.col++
	}
	l.pos++
}

func (l *lexer) match(expected rune) bool {
	if l.pos >= len(l.source) || l.source[l.pos] != expected {
		return false
	}
	l.advance()
	return true
}

func (l *lexer) stringToken(line, col int) token {
	l.advance()
	var b strings.Builder
	for l.pos < len(l.source) {
		r := l.source[l.pos]
		if r == '"' {
			l.advance()
			return token{tokString, b.String(), line, col}
		}
		if r == '\\' && l.pos+1 < len(l.source) {
			l.advance()
			r = l.source[l.pos]
		}
		b.WriteRune(r)
		l.advance()
	}
	return token{tokString, b.String(), line, col}
}

type Parser struct {
	lexer *lexer
	cur   token
}

func Parse(source string) (ast.Document, error) {
	p := &Parser{lexer: newLexer(source)}
	p.advance()
	return p.document()
}

func (p *Parser) advance() { p.cur = p.lexer.next() }

func (p *Parser) peek() token {
	copyLexer := *p.lexer
	return copyLexer.next()
}

func (p *Parser) document() (ast.Document, error) {
	var result ast.Document
	for p.cur.kind != tokEOF {
		if p.cur.kind != tokIdent || p.cur.text != "chain" {
			return ast.Document{}, p.errorf("expected chain, got %q", p.cur.text)
		}
		p.advance()
		if p.cur.kind != tokIdent {
			return ast.Document{}, p.errorf("expected chain name")
		}
		name := p.cur.text
		p.advance()
		var params []string
		if p.cur.kind == tokLParen {
			var err error
			params, err = p.parameters()
			if err != nil {
				return ast.Document{}, err
			}
		}
		if err := p.expect(tokLBrace); err != nil {
			return ast.Document{}, err
		}
		body, err := p.expression(0)
		if err != nil {
			return ast.Document{}, err
		}
		if err := p.expect(tokRBrace); err != nil {
			return ast.Document{}, err
		}
		result.Chains = append(result.Chains, ast.Chain{Name: name, Params: params, Body: body})
	}
	return result, nil
}

func (p *Parser) parameters() ([]string, error) {
	if err := p.expect(tokLParen); err != nil {
		return nil, err
	}
	var result []string
	for p.cur.kind != tokRParen {
		if p.cur.kind != tokIdent {
			return nil, p.errorf("expected parameter name")
		}
		result = append(result, p.cur.text)
		p.advance()
		if p.cur.kind != tokComma {
			break
		}
		p.advance()
	}
	if err := p.expect(tokRParen); err != nil {
		return nil, err
	}
	return result, nil
}

func (p *Parser) expression(minPrecedence int) (ast.Expr, error) {
	left, err := p.unary()
	if err != nil {
		return nil, err
	}
	for {
		op, ok := p.currentOperator()
		if !ok {
			break
		}
		precedence := operatorPrecedence(op)
		if precedence < minPrecedence {
			break
		}
		p.advance()
		right, err := p.expression(precedence + 1)
		if err != nil {
			return nil, err
		}
		left = ast.Binary{Operator: op, Left: left, Right: right}
	}
	return left, nil
}

func (p *Parser) unary() (ast.Expr, error) {
	if op, ok := p.currentOperator(); ok && (op == "!" || op == "-" || op == "NOT") {
		p.advance()
		expr, err := p.unary()
		if err != nil {
			return nil, err
		}
		return ast.Unary{Operator: op, Expr: expr}, nil
	}
	return p.primary()
}

func (p *Parser) primary() (ast.Expr, error) {
	switch p.cur.kind {
	case tokIdent:
		name := p.cur.text
		p.advance()
		if strings.EqualFold(name, "true") {
			return ast.Literal{Value: true}, nil
		}
		if strings.EqualFold(name, "false") {
			return ast.Literal{Value: false}, nil
		}
		if strings.EqualFold(name, "nil") {
			return ast.Literal{Value: nil}, nil
		}
		if p.cur.kind == tokLParen {
			return p.call(name)
		}
		return ast.NodeRef{Name: name}, nil
	case tokVariable:
		path := p.cur.text
		p.advance()
		return ast.Variable{Path: path}, nil
	case tokString:
		value := p.cur.text
		p.advance()
		return ast.Literal{Value: value}, nil
	case tokNumber:
		text := p.cur.text
		p.advance()
		if strings.Contains(text, ".") {
			value, err := strconv.ParseFloat(text, 64)
			if err != nil {
				return nil, p.errorf("invalid number %q", text)
			}
			return ast.Literal{Value: value}, nil
		}
		value, err := strconv.Atoi(text)
		if err != nil {
			return nil, p.errorf("invalid number %q", text)
		}
		return ast.Literal{Value: value}, nil
	case tokLBrace:
		return p.mapExpr()
	case tokLParen:
		p.advance()
		result, err := p.expression(0)
		if err != nil {
			return nil, err
		}
		if err := p.expect(tokRParen); err != nil {
			return nil, err
		}
		return result, nil
	default:
		return nil, p.errorf("expected expression, got %q", p.cur.text)
	}
}

func (p *Parser) call(name string) (ast.Expr, error) {
	if err := p.expect(tokLParen); err != nil {
		return nil, err
	}
	call := ast.Call{Operator: name, Named: make(map[string]ast.Expr)}
	for p.cur.kind != tokRParen {
		if p.cur.kind == tokIdent && p.peek().kind == tokAssign {
			key := p.cur.text
			p.advance()
			p.advance()
			value, err := p.expression(0)
			if err != nil {
				return nil, err
			}
			call.Named[key] = value
		} else {
			value, err := p.expression(0)
			if err != nil {
				return nil, err
			}
			call.Args = append(call.Args, value)
		}
		if p.cur.kind != tokComma {
			break
		}
		p.advance()
	}
	if err := p.expect(tokRParen); err != nil {
		return nil, err
	}
	return call, nil
}

func (p *Parser) mapExpr() (ast.Expr, error) {
	p.advance()
	result := ast.MapExpr{}
	for p.cur.kind != tokRBrace {
		if p.cur.kind != tokString && p.cur.kind != tokIdent {
			return nil, p.errorf("expected map key")
		}
		key := p.cur.text
		p.advance()
		if err := p.expect(tokColon); err != nil {
			return nil, err
		}
		value, err := p.expression(0)
		if err != nil {
			return nil, err
		}
		result.Entries = append(result.Entries, ast.MapEntry{Key: key, Value: value})
		if p.cur.kind != tokComma {
			break
		}
		p.advance()
	}
	if err := p.expect(tokRBrace); err != nil {
		return nil, err
	}
	return result, nil
}

func (p *Parser) currentOperator() (string, bool) {
	if p.cur.kind == tokOperator {
		return strings.ToUpper(p.cur.text), true
	}
	if p.cur.kind == tokIdent {
		value := strings.ToUpper(p.cur.text)
		if value == "AND" || value == "OR" || value == "NOT" {
			return value, true
		}
	}
	return "", false
}

func operatorPrecedence(op string) int {
	switch op {
	case "OR":
		return 1
	case "AND":
		return 2
	case "==", "!=", ">", ">=", "<", "<=":
		return 3
	case "+", "-":
		return 4
	case "*", "/":
		return 5
	default:
		return -1
	}
}

func (p *Parser) expect(kind tokenKind) error {
	if p.cur.kind != kind {
		return p.errorf("expected %s, got %q", tokenName(kind), p.cur.text)
	}
	p.advance()
	return nil
}

func (p *Parser) errorf(format string, args ...any) error {
	return fmt.Errorf("%w at %d:%d: %s", core.ErrRuleSyntax, p.cur.line, p.cur.col, fmt.Sprintf(format, args...))
}

func tokenName(kind tokenKind) string {
	return map[tokenKind]string{
		tokLBrace: "{", tokRBrace: "}", tokLParen: "(", tokRParen: ")",
		tokComma: ",", tokColon: ":", tokAssign: "=",
	}[kind]
}
