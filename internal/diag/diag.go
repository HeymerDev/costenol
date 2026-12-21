// Package diag defines the diagnostics (compile errors) reported to the user.
//
// The text printed to the user is in Spanish, because it is part of the
// Costeñol language:
//
//	Error en línea 4, columna 8: Tipos incompatibles
//	Error sintáctico en línea 7, columna 23
package diag

import (
	"fmt"

	"github.com/HeymerDev/costenol/v2/internal/token"
)

// Kind classifies a diagnostic.
type Kind int

const (
	// Syntax is a lexical or syntax error. Its Message is an internal detail
	// (in English) that is not printed.
	Syntax Kind = iota
	// Semantic is a type or variable error. Its Message is printed as is.
	Semantic
)

// Diagnostic is one error found while compiling.
type Diagnostic struct {
	Kind    Kind
	Pos     token.Pos
	Message string
}

// String returns the text printed to the user.
func (d Diagnostic) String() string {
	where := fmt.Sprintf("línea %d", d.Pos.Line)
	if d.Pos.Column > 0 {
		where += fmt.Sprintf(", columna %d", d.Pos.Column)
	}
	if d.Kind == Syntax {
		return "Error sintáctico en " + where
	}
	return fmt.Sprintf("Error en %s: %s", where, d.Message)
}

// Errorf builds a semantic diagnostic.
func Errorf(pos token.Pos, format string, args ...any) Diagnostic {
	return Diagnostic{Kind: Semantic, Pos: pos, Message: fmt.Sprintf(format, args...)}
}

// SyntaxError builds a syntax diagnostic with an internal detail message.
func SyntaxError(pos token.Pos, detail string) Diagnostic {
	return Diagnostic{Kind: Syntax, Pos: pos, Message: detail}
}
