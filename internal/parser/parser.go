// Package parser builds the syntax tree of one Costeñol line from its tokens.
//
// Grammar of a line:
//
//	line        = stmt | ifHeader | elseHeader | "}"
//	ifHeader    = "Si" "(" expr ")" "{"
//	elseHeader  = [ "}" ] "Sino" [ "Si" "(" expr ")" ] "{"
//	stmt        = declaration | capture | print | assignment
//	declaration = IDENT TYPE ";"
//	capture     = IDENT "=" "Captura" "." TYPE "(" ")" ";"
//	print       = "Mensaje" "." "Texto" "(" arg { "," arg } ")" ";"
//	arg         = TEXT | IDENT
//	assignment  = IDENT "=" expr ";"
//	expr        = and { "O" and }
//	and         = not { "Y" not }
//	not         = "No" not | comparison
//	comparison  = sum [ ("==" | "!=" | "<" | "<=" | ">" | ">=") sum ]
//	sum         = term { ("+" | "-") term }
//	term        = factor { ("*" | "/") factor }
//	factor      = "-" factor | primary
//	primary     = INT | REAL | TEXT | IDENT | "(" expr ")"
//
// TYPE is one of the identifiers Entero, Real, Texto or Logico.
package parser

import (
	"fmt"
	"strconv"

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

// expectBlockStart requires "{" as the last token of the line.
func (p *parser) expectBlockStart() (token.Pos, error) {
	brace, err := p.expect(token.LBrace)
	if err != nil {
		return token.Pos{}, err
	}
	if _, extra := p.peek(0); extra {
		return token.Pos{}, p.errorf("the block must start on the next line")
	}
	return brace.Pos, nil
}

func (p *parser) parseStmt() (ast.Stmt, error) {
	if p.at(token.RBrace) {
		return p.parseBlockEnd()
	}
	first, ok := p.peek(0)
	if !ok || first.Kind != token.Ident {
		return nil, p.errorf("expected a statement")
	}
	second, ok := p.peek(1)
	switch {
	case first.Lit == "Si" && ok && second.Kind == token.LParen:
		p.pos++
		cond, err := p.parseCondition()
		if err != nil {
			return nil, err
		}
		brace, err := p.expectBlockStart()
		if err != nil {
			return nil, err
		}
		return &ast.IfHeader{Cond: cond, Brace: brace}, nil
	case first.Lit == "Sino" && (!ok || second.Kind == token.LBrace || second.Lit == "Si"):
		return p.parseElse(false)
	}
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
		if third, _ := p.peek(2); third.Kind == token.Ident && third.Lit == "Captura" {
			return p.parseCapture()
		}
		return p.parseAssignment()
	}

	p.pos++
	return nil, p.errorf("unexpected %s", second.Kind)
}

// parseBlockEnd parses a line that starts with "}".
func (p *parser) parseBlockEnd() (ast.Stmt, error) {
	end, _ := p.expect(token.RBrace)
	if p.atWord("Sino") {
		return p.parseElse(true)
	}
	if _, extra := p.peek(0); extra {
		return nil, p.errorf("unexpected token after '}'")
	}
	return &ast.BlockEnd{Pos: end.Pos}, nil
}

func (p *parser) parseElse(closes bool) (ast.Stmt, error) {
	word, _ := p.expect(token.Ident) // "Sino", already checked
	header := &ast.ElseHeader{Pos: word.Pos, Closes: closes}

	var err error
	if p.atWord("Si") {
		p.pos++
		if header.Cond, err = p.parseCondition(); err != nil {
			return nil, err
		}
	}
	if header.Brace, err = p.expectBlockStart(); err != nil {
		return nil, err
	}
	return header, nil
}

// parseCondition parses "(" expr ")".
func (p *parser) parseCondition() (ast.Expr, error) {
	if _, err := p.expect(token.LParen); err != nil {
		return nil, err
	}
	cond, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(token.RParen); err != nil {
		return nil, err
	}
	return cond, nil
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

	return &ast.Assignment{Name: name.Lit, NamePos: name.Pos, Value: value, ValuePos: valueTok.Pos}, nil
}

// parseBinary parses operands joined by any of ops, left-associative.
func (p *parser) parseBinary(operand func() (ast.Expr, error), ops ...token.Kind) (ast.Expr, error) {
	x, err := operand()
	if err != nil {
		return nil, err
	}
	for {
		op, pos, ok := p.operator()
		if !ok || !containsKind(ops, op) {
			return x, nil
		}
		p.pos++
		y, err := operand()
		if err != nil {
			return nil, err
		}
		x = &ast.Binary{Op: op, OpPos: pos, X: x, Y: y}
	}
}

var wordOperators = map[string]token.Kind{"Y": token.And, "O": token.Or, "No": token.Not}

// operator returns the kind of the current token, turning the words Y, O and
// No into operators.
func (p *parser) operator() (kind token.Kind, pos token.Pos, ok bool) {
	t, ok := p.peek(0)
	if t.Kind == token.Ident {
		if op, isWord := wordOperators[t.Lit]; isWord {
			return op, t.Pos, ok
		}
	}
	return t.Kind, t.Pos, ok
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
	return p.parseBinary(p.parseAnd, token.Or)
}

func (p *parser) parseAnd() (ast.Expr, error) {
	return p.parseBinary(p.parseNot, token.And)
}

func (p *parser) parseNot() (ast.Expr, error) {
	op, pos, ok := p.operator()
	if !ok || op != token.Not {
		return p.parseComparison()
	}
	p.pos++
	x, err := p.parseNot()
	if err != nil {
		return nil, err
	}
	return &ast.Unary{Op: token.Not, OpPos: pos, X: x}, nil
}

// parseComparison accepts a single comparison: a < b < c is a syntax error.
func (p *parser) parseComparison() (ast.Expr, error) {
	x, err := p.parseSum()
	if err != nil {
		return nil, err
	}
	op, pos, ok := p.operator()
	if !ok || !op.IsComparison() {
		return x, nil
	}
	p.pos++
	y, err := p.parseSum()
	if err != nil {
		return nil, err
	}
	return &ast.Binary{Op: op, OpPos: pos, X: x, Y: y}, nil
}

func (p *parser) parseSum() (ast.Expr, error) {
	return p.parseBinary(p.parseTerm, token.Plus, token.Minus)
}

func (p *parser) parseTerm() (ast.Expr, error) {
	return p.parseBinary(p.parseFactor, token.Star, token.Slash)
}

func (p *parser) parseFactor() (ast.Expr, error) {
	if minus, _ := p.peek(0); minus.Kind == token.Minus {
		p.pos++
		x, err := p.parseFactor()
		if err != nil {
			return nil, err
		}
		return &ast.Unary{Op: token.Minus, OpPos: minus.Pos, X: x}, nil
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
		return &ast.IntLit{Value: v, Pos: t.Pos}, nil

	case token.Real:
		v, err := strconv.ParseFloat(t.Lit, 64)
		if err != nil {
			return nil, p.errorf("invalid number %q", t.Lit)
		}
		p.pos++
		return &ast.RealLit{Value: v, Pos: t.Pos}, nil

	case token.Text:
		p.pos++
		return &ast.TextLit{Value: t.Lit, Pos: t.Pos}, nil

	case token.Ident:
		if t.Lit == "Captura" {
			return nil, p.errorf("Captura can only be used alone: x = Captura.Tipo();")
		}
		p.pos++
		// verdadero and falso are reserved words, so they are always boolean
		// literals (quirk R11 in the spec, fixed).
		if t.Lit == "verdadero" || t.Lit == "falso" {
			return &ast.BoolLit{Value: t.Lit == "verdadero", Pos: t.Pos}, nil
		}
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
		return &ast.Paren{X: x, Pos: t.Pos}, nil
	}

	return nil, p.errorf("expected a value, found %s", t.Kind)
}
