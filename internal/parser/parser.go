// Package parser builds the statement of one Costeñol line from its tokens.
//
// Grammar (one statement per line):
//
//	stmt        = declaration | capture | print | assignment
//	declaration = IDENT TYPE ";"
//	capture     = IDENT "=" "Captura" "." TYPE "(" ")" ";"
//	print       = "Mensaje" "." "Texto" "(" arg { "," arg } ")" ";"
//	arg         = TEXT | IDENT
//	assignment  = IDENT "=" expr ";"
//	expr        = term { ("+" | "-") term }
//	term        = factor { ("*" | "/") factor }
//	factor      = "-" factor | primary
//	primary     = INT | REAL | TEXT | IDENT | "(" expr ")"
//
// TYPE is one of the identifiers Entero, Real, Texto or Logico.
package parser

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/HeymerDev/costenol/v2/internal/ast"
	"github.com/HeymerDev/costenol/v2/internal/token"
)

// Error is a syntax error at a position in the line.
type Error struct {
	Pos token.Pos
	Msg string
}

func (e *Error) Error() string { return fmt.Sprintf("%s: %s", e.Pos, e.Msg) }

// ParseLine parses the tokens of one non-empty line into a statement.
func ParseLine(toks []token.Token) (ast.Stmt, error) {
	p := &parser{toks: toks}
	return p.parseStmt()
}

type parser struct {
	toks []token.Token
	pos  int
}

// peek returns the token n places ahead of the current one, if any.
func (p *parser) peek(n int) (token.Token, bool) {
	if i := p.pos + n; i < len(p.toks) {
		return p.toks[i], true
	}
	return token.Token{}, false
}

func (p *parser) at(kind token.Kind) bool {
	t, ok := p.peek(0)
	return ok && t.Kind == kind
}

func (p *parser) atWord(word string) bool {
	t, ok := p.peek(0)
	return ok && t.Kind == token.Ident && t.Lit == word
}

// errorf reports an error at the current token, or just after the last token
// when the line ended too early.
func (p *parser) errorf(format string, args ...any) error {
	var pos token.Pos
	if t, ok := p.peek(0); ok {
		pos = t.Pos
	} else if n := len(p.toks); n > 0 {
		last := p.toks[n-1]
		pos = last.Pos
		pos.Column += len([]rune(last.Lit))
		if last.Kind == token.Text {
			pos.Column += 2 // the quotes are not part of Lit
		}
	}
	return &Error{Pos: pos, Msg: fmt.Sprintf(format, args...)}
}

func (p *parser) expect(kind token.Kind) (token.Token, error) {
	if !p.at(kind) {
		return token.Token{}, p.errorf("expected %s", kind)
	}
	t := p.toks[p.pos]
	p.pos++
	return t, nil
}

func (p *parser) expectWord(word string) error {
	if !p.atWord(word) {
		return p.errorf("expected '%s'", word)
	}
	p.pos++
	return nil
}

func (p *parser) expectType() (ast.Type, error) {
	if t, ok := p.peek(0); ok && t.Kind == token.Ident {
		if typ, ok := ast.ParseType(t.Lit); ok {
			p.pos++
			return typ, nil
		}
	}
	return "", p.errorf("expected a type (Entero, Real, Texto or Logico)")
}

// expectEnd requires ";" as the last token of the line.
func (p *parser) expectEnd() error {
	if _, err := p.expect(token.Semicolon); err != nil {
		return err
	}
	if _, extra := p.peek(0); extra {
		return p.errorf("unexpected token after ';'")
	}
	return nil
}

// Outside declarations and Mensaje.Texto, a name cannot start with ñ
// (quirk R2 in the spec, kept for now).
func startsWithEnie(name string) bool {
	return strings.HasPrefix(name, "ñ") || strings.HasPrefix(name, "Ñ")
}

func (p *parser) parseStmt() (ast.Stmt, error) {
	first, ok := p.peek(0)
	if !ok || first.Kind != token.Ident {
		return nil, p.errorf("expected a statement")
	}
	second, ok := p.peek(1)
	if !ok {
		p.pos++
		return nil, p.errorf("incomplete statement")
	}

	switch {
	case first.Lit == "Mensaje" && second.Kind == token.Dot:
		return p.parsePrint()
	case second.Kind == token.Ident:
		return p.parseDeclaration()
	case second.Kind == token.Assign:
		if startsWithEnie(first.Lit) {
			return nil, p.errorf("invalid variable name %q", first.Lit)
		}
		if third, _ := p.peek(2); third.Kind == token.Ident && third.Lit == "Captura" {
			return p.parseCapture()
		}
		return p.parseAssignment()
	}

	p.pos++
	return nil, p.errorf("unexpected %s", second.Kind)
}

func (p *parser) parseDeclaration() (ast.Stmt, error) {
	name, _ := p.expect(token.Ident)
	typ, err := p.expectType()
	if err != nil {
		return nil, err
	}
	if err := p.expectEnd(); err != nil {
		return nil, err
	}
	return &ast.Declaration{Name: name.Lit, NamePos: name.Pos, Type: typ}, nil
}

func (p *parser) parseCapture() (ast.Stmt, error) {
	name, _ := p.expect(token.Ident)
	p.pos += 2 // "=" and "Captura", already checked by parseStmt

	if _, err := p.expect(token.Dot); err != nil {
		return nil, err
	}
	typeTok, _ := p.peek(0)
	typ, err := p.expectType()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(token.LParen); err != nil {
		return nil, err
	}
	if _, err := p.expect(token.RParen); err != nil {
		return nil, err
	}
	if err := p.expectEnd(); err != nil {
		return nil, err
	}
	return &ast.Capture{Name: name.Lit, NamePos: name.Pos, Type: typ, TypePos: typeTok.Pos}, nil
}

func (p *parser) parsePrint() (ast.Stmt, error) {
	p.pos += 2 // "Mensaje" and ".", already checked by parseStmt

	if err := p.expectWord("Texto"); err != nil {
		return nil, err
	}
	if _, err := p.expect(token.LParen); err != nil {
		return nil, err
	}

	var args []ast.PrintArg
	for {
		t, ok := p.peek(0)
		if !ok || (t.Kind != token.Text && t.Kind != token.Ident) {
			return nil, p.errorf("expected a text or a variable")
		}
		args = append(args, ast.PrintArg{Value: t.Lit, IsVar: t.Kind == token.Ident, Pos: t.Pos})
		p.pos++

		if !p.at(token.Comma) {
			break
		}
		p.pos++
	}

	if _, err := p.expect(token.RParen); err != nil {
		return nil, err
	}
	if err := p.expectEnd(); err != nil {
		return nil, err
	}
	return &ast.Print{Args: args}, nil
}

func (p *parser) parseAssignment() (ast.Stmt, error) {
	name, _ := p.expect(token.Ident)
	p.pos++ // "=", already checked by parseStmt

	valueTok, _ := p.peek(0)
	value, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if err := p.expectEnd(); err != nil {
		return nil, err
	}

	// `x = verdadero;` and `x = falso;` are boolean literals even if a
	// variable has that name (quirk R11 in the spec, kept for now).
	if id, ok := value.(*ast.Ident); ok && (id.Name == "verdadero" || id.Name == "falso") {
		value = &ast.BoolLit{Value: id.Name == "verdadero"}
	}

	return &ast.Assignment{Name: name.Lit, NamePos: name.Pos, Value: value, ValuePos: valueTok.Pos}, nil
}

// parseBinary parses operands joined by any of ops, left-associative.
func (p *parser) parseBinary(operand func() (ast.Expr, error), ops ...token.Kind) (ast.Expr, error) {
	x, err := operand()
	if err != nil {
		return nil, err
	}
	for {
		t, ok := p.peek(0)
		if !ok || !containsKind(ops, t.Kind) {
			return x, nil
		}
		p.pos++
		y, err := operand()
		if err != nil {
			return nil, err
		}
		x = &ast.Binary{Op: t.Kind, OpPos: t.Pos, X: x, Y: y}
	}
}

func containsKind(kinds []token.Kind, k token.Kind) bool {
	for _, kind := range kinds {
		if kind == k {
			return true
		}
	}
	return false
}

func (p *parser) parseExpr() (ast.Expr, error) {
	return p.parseBinary(p.parseTerm, token.Plus, token.Minus)
}

func (p *parser) parseTerm() (ast.Expr, error) {
	return p.parseBinary(p.parseFactor, token.Star, token.Slash)
}

func (p *parser) parseFactor() (ast.Expr, error) {
	if p.at(token.Minus) {
		p.pos++
		x, err := p.parseFactor()
		if err != nil {
			return nil, err
		}
		return &ast.Unary{Op: token.Minus, X: x}, nil
	}
	return p.parsePrimary()
}

func (p *parser) parsePrimary() (ast.Expr, error) {
	t, ok := p.peek(0)
	if !ok {
		return nil, p.errorf("expected a value")
	}

	switch t.Kind {
	case token.Int:
		v, err := strconv.ParseInt(t.Lit, 10, 64)
		if err != nil {
			return nil, p.errorf("integer out of range %q", t.Lit)
		}
		p.pos++
		return &ast.IntLit{Value: v}, nil

	case token.Real:
		v, err := strconv.ParseFloat(t.Lit, 64)
		if err != nil {
			return nil, p.errorf("invalid number %q", t.Lit)
		}
		p.pos++
		return &ast.RealLit{Value: v}, nil

	case token.Text:
		p.pos++
		return &ast.TextLit{Value: t.Lit, Pos: t.Pos}, nil

	case token.Ident:
		if t.Lit == "Captura" {
			return nil, p.errorf("Captura can only be used alone: x = Captura.Tipo();")
		}
		if startsWithEnie(t.Lit) {
			return nil, p.errorf("invalid variable name %q", t.Lit)
		}
		p.pos++
		return &ast.Ident{Name: t.Lit, Pos: t.Pos}, nil

	case token.LParen:
		p.pos++
		x, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(token.RParen); err != nil {
			return nil, err
		}
		return &ast.Paren{X: x}, nil
	}

	return nil, p.errorf("expected a value, found %s", t.Kind)
}
