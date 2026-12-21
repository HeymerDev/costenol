// Package ast declares the syntax tree of Costeñol.
//
// A program is a list of statements, exactly one per source line.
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

func (*Declaration) stmtNode() {}
func (*Capture) stmtNode()     {}
func (*Print) stmtNode()       {}
func (*Assignment) stmtNode()  {}

// ---------------------------------------------------------------------------
// Expressions

// Expr is an expression on the right-hand side of an assignment.
type Expr interface {
	exprNode()
}

// IntLit is an integer literal such as 42.
type IntLit struct{ Value int64 }

// RealLit is a real literal such as 3.14.
type RealLit struct{ Value float64 }

// TextLit is a text literal such as "hola".
type TextLit struct {
	Value string
	Pos   token.Pos
}

// BoolLit is `verdadero` or `falso`. The parser only produces it when the
// whole right-hand side is one of those words, because they are not reserved
// (quirk R11 in the spec).
type BoolLit struct{ Value bool }

// Ident is a variable reference.
type Ident struct {
	Name string
	Pos  token.Pos
}

// Unary is a prefix operation; the only operator is token.Minus.
type Unary struct {
	Op token.Kind
	X  Expr
}

// Binary is X Op Y, with Op one of token.Plus, Minus, Star or Slash.
type Binary struct {
	Op    token.Kind
	OpPos token.Pos
	X, Y  Expr
}

// Paren is an expression between parentheses.
type Paren struct{ X Expr }

func (*IntLit) exprNode()  {}
func (*RealLit) exprNode() {}
func (*TextLit) exprNode() {}
func (*BoolLit) exprNode() {}
func (*Ident) exprNode()   {}
func (*Unary) exprNode()   {}
func (*Binary) exprNode()  {}
func (*Paren) exprNode()   {}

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
