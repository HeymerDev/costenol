// Package token defines the lexical tokens of Costeñol and their positions.
package token

import "fmt"

// Kind identifies the class of a token.
type Kind int

const (
	Illegal Kind = iota

	Ident // nombre, Entero, Mensaje, verdadero...
	Int   // 42
	Real  // 3.14
	Text  // "hola" (Lit holds the content without quotes)

	Dot       // .
	Comma     // ,
	Assign    // =
	Semicolon // ;
	LParen    // (
	RParen    // )
	Plus      // +
	Minus     // -
	Star      // *
	Slash     // /
	LBrace    // {
	RBrace    // }

	Equal        // ==
	NotEqual     // !=
	Less         // <
	LessEqual    // <=
	Greater      // >
	GreaterEqual // >=

	// The lexer reads these words as identifiers; the parser turns them into
	// operators.
	And // Y
	Or  // O
	Not // No
)

var kindNames = [...]string{
	Illegal:   "ILLEGAL",
	Ident:     "identifier",
	Int:       "integer",
	Real:      "real",
	Text:      "text",
	Dot:       "'.'",
	Comma:     "','",
	Assign:    "'='",
	Semicolon: "';'",
	LParen:    "'('",
	RParen:    "')'",
	Plus:      "'+'",
	Minus:     "'-'",
	Star:      "'*'",
	Slash:     "'/'",
	LBrace:    "'{'",
	RBrace:    "'}'",

	Equal:        "'=='",
	NotEqual:     "'!='",
	Less:         "'<'",
	LessEqual:    "'<='",
	Greater:      "'>'",
	GreaterEqual: "'>='",

	And: "'Y'",
	Or:  "'O'",
	Not: "'No'",
}

func (k Kind) String() string {
	if k >= 0 && int(k) < len(kindNames) && kindNames[k] != "" {
		return kindNames[k]
	}
	return fmt.Sprintf("Kind(%d)", int(k))
}

// IsOperator reports whether k is an arithmetic operator.
func (k Kind) IsOperator() bool {
	return k == Plus || k == Minus || k == Star || k == Slash
}

// IsComparison reports whether k compares two values.
func (k Kind) IsComparison() bool { return k >= Equal && k <= GreaterEqual }

// Pos is a position in a source file. Line and Column start at 1 and
// Column counts characters (runes), not bytes.
type Pos struct {
	Line   int
	Column int
}

func (p Pos) String() string { return fmt.Sprintf("%d:%d", p.Line, p.Column) }

// Token is a lexical unit with its literal text and position.
type Token struct {
	Kind Kind
	Lit  string
	Pos  Pos
}

func (t Token) String() string {
	return fmt.Sprintf("%s %s %q", t.Pos, t.Kind, t.Lit)
}
