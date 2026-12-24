// Package ast declares the syntax tree of Costeñol.
//
// A program is a list of statements. Each source line holds one statement, or
// the start or end of a block.
package ast

import "github.com/HeymerDev/costenol/v2/internal/token"

// Type is one of the four data types of the language. Its value is the
// Spanish keyword used in source code.
type Type string

const (
	TypeInt  Type = "Entero"
	TypeReal Type = "Real"
	TypeText Type = "Texto"
	TypeBool Type = "Logico"
)

// ParseType returns the Type named by a keyword such as "Entero".
func ParseType(s string) (Type, bool) {
	switch t := Type(s); t {
	case TypeInt, TypeReal, TypeText, TypeBool:
		return t, true
	}
	return "", false
}

// IsNumeric reports whether values of t can be used in arithmetic.
func (t Type) IsNumeric() bool { return t == TypeInt || t == TypeReal }

// ---------------------------------------------------------------------------
// Statements

// Stmt is a statement.
type Stmt interface {
	stmtNode()
}

// Declaration is `nombre Tipo;`.
type Declaration struct {
	Name    string
	NamePos token.Pos
	Type    Type
}

// Capture is `nombre = Captura.Tipo();`: it reads a value from standard input.
type Capture struct {
	Name    string
	NamePos token.Pos
	Type    Type
	TypePos token.Pos // position of the type in Captura.Tipo()
}

// Print is `Mensaje.Texto(arg, ...);`.
type Print struct {
	Args []PrintArg
}

// PrintArg is an argument of Mensaje.Texto: a text literal or a variable name.
type PrintArg struct {
	Value string // the text without quotes, or the variable name
	IsVar bool
	Pos   token.Pos
}

// Assignment is `nombre = expresión;`.
type Assignment struct {
	Name     string
	NamePos  token.Pos
	Value    Expr
	ValuePos token.Pos // position of the first token of Value
}

// If is `Si (condición) { ... } Sino { ... }`. `Sino Si` is an If alone in Else.
type If struct {
	// Cond is nil when the condition has a syntax error. The program does
	// not run, but its blocks are still checked.
	Cond       Expr
	Then, Else []Stmt
}

// Bad is a line with a syntax error. Name is the variable it seems to assign,
// or "".
type Bad struct{ Name string }

// The parser reads one line at a time, so it returns the lines of a block
// separately. The compiler joins them into an If; they are not part of a
// finished program.
type (
	// IfHeader is `Si (condición) {`.
	IfHeader struct {
		Cond  Expr
		Brace token.Pos
	}
	// ElseHeader is `} Sino {` or `} Sino Si (condición) {`. The `}` can also
	// be on its own line before it.
	ElseHeader struct {
		Pos    token.Pos // position of Sino
		Closes bool      // the line starts with `}`
		Cond   Expr      // nil without Si
		Brace  token.Pos
	}
	// BlockEnd is `}`.
	BlockEnd struct{ Pos token.Pos }
)

func (*If) stmtNode()          {}
func (*Bad) stmtNode()         {}
func (*IfHeader) stmtNode()    {}
func (*ElseHeader) stmtNode()  {}
func (*BlockEnd) stmtNode()    {}
func (*Declaration) stmtNode() {}
func (*Capture) stmtNode()     {}
func (*Print) stmtNode()       {}
func (*Assignment) stmtNode()  {}

// ---------------------------------------------------------------------------
// Expressions

// Expr is a value: the right-hand side of an assignment or a condition.
type Expr interface {
	exprNode()
}

// IntLit is an integer literal such as 42.
type IntLit struct {
	Value int64
	Pos   token.Pos
}

// RealLit is a real literal such as 3.14.
type RealLit struct {
	Value float64
	Pos   token.Pos
}

// TextLit is a text literal such as "hola".
type TextLit struct {
	Value string
	Pos   token.Pos
}

// BoolLit is `verdadero` or `falso`, which are reserved words.
type BoolLit struct {
	Value bool
	Pos   token.Pos
}

// Ident is a variable reference.
type Ident struct {
	Name string
	Pos  token.Pos
}

// Unary is a prefix operation, with Op token.Minus or token.Not.
type Unary struct {
	Op    token.Kind
	OpPos token.Pos
	X     Expr
}

// Binary is X Op Y, with Op an arithmetic operator, a comparison, token.And
// or token.Or.
type Binary struct {
	Op    token.Kind
	OpPos token.Pos
	X, Y  Expr
}

// Paren is an expression between parentheses.
type Paren struct {
	X   Expr
	Pos token.Pos // position of "("
}

func (*IntLit) exprNode()  {}
func (*RealLit) exprNode() {}
func (*TextLit) exprNode() {}
func (*BoolLit) exprNode() {}
func (*Ident) exprNode()   {}
func (*Unary) exprNode()   {}
func (*Binary) exprNode()  {}
func (*Paren) exprNode()   {}

// StartPos returns the position of the first character of e.
func StartPos(e Expr) token.Pos {
	switch n := e.(type) {
	case *IntLit:
		return n.Pos
	case *RealLit:
		return n.Pos
	case *TextLit:
		return n.Pos
	case *BoolLit:
		return n.Pos
	case *Ident:
		return n.Pos
	case *Unary:
		return n.OpPos
	case *Binary:
		return StartPos(n.X)
	case *Paren:
		return n.Pos
	}
	return token.Pos{}
}

// Unparen removes the parentheses around e.
func Unparen(e Expr) Expr {
	for {
		p, ok := e.(*Paren)
		if !ok {
			return e
		}
		e = p.X
	}
}

// Walk calls fn for e and every expression inside it, in source order
// (left to right, parents before children).
func Walk(e Expr, fn func(Expr)) {
	if e == nil {
		return
	}
	fn(e)
	switch n := e.(type) {
	case *Unary:
		Walk(n.X, fn)
	case *Binary:
		Walk(n.X, fn)
		Walk(n.Y, fn)
	case *Paren:
		Walk(n.X, fn)
	}
}
