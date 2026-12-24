package compiler

import (
	"reflect"
	"strings"
	"testing"

	"github.com/HeymerDev/costenol/v2/internal/ast"
	"github.com/HeymerDev/costenol/v2/internal/diag"
	"github.com/HeymerDev/costenol/v2/internal/token"
)

func messages(diags []diag.Diagnostic) []string {
	var out []string
	for _, d := range diags {
		out = append(out, d.String())
	}
	return out
}

func TestCompileValidProgram(t *testing.T) {
	src := strings.Join([]string{
		"edad Entero;",
		"nombre Texto;",
		"",
		"nombre = Captura.Texto();",
		"edad = Captura.Entero();",
		"edad = edad + 1;",
		`Mensaje.Texto("Hola ", nombre, ", tendrás ", edad);`,
	}, "\n")

	prog, diags := Compile(src)
	if len(diags) > 0 {
		t.Fatalf("unexpected diagnostics: %q", messages(diags))
	}

	var kinds []string
	for _, s := range prog.Stmts {
		switch s.(type) {
		case *ast.Declaration:
			kinds = append(kinds, "decl")
		case *ast.Capture:
			kinds = append(kinds, "capture")
		case *ast.Assignment:
			kinds = append(kinds, "assign")
		case *ast.Print:
			kinds = append(kinds, "print")
		}
	}
	want := []string{"decl", "decl", "capture", "capture", "assign", "print"}
	if !reflect.DeepEqual(kinds, want) {
		t.Errorf("statements = %v, want %v", kinds, want)
	}
}

func TestCompileReportsEveryErrorInLineOrder(t *testing.T) {
	src := strings.Join([]string{
		"x Entero",         // 1: missing ';'
		"x Entero;",        // 2: ok, because line 1 declared nothing
		"",                 // 3: empty lines still count
		"y = 5;",           // 4: undefined
		`t = "abc;`,        // 5: unterminated text
		"x Texto;",         // 6: duplicate
		"x = 2 % 3;",       // 7: '%' is not an operator
		"Mensaje.Texto();", // 8: no arguments
	}, "\n")

	_, diags := Compile(src)
	want := []string{
		"Error sintáctico en línea 1, columna 9",
		"Error en línea 4, columna 1: Variable 'y' no definida",
		"Error sintáctico en línea 5, columna 5",
		"Error en línea 6, columna 1: La variable 'x' ya fue declarada",
		"Error sintáctico en línea 7, columna 7",
		"Error sintáctico en línea 8, columna 15",
	}
	if got := messages(diags); !reflect.DeepEqual(got, want) {
		t.Errorf("diagnostics:\n got: %q\nwant: %q", got, want)
	}
}

func TestSyntaxErrorInAnAssignmentDoesNotCascade(t *testing.T) {
	// Line 2 cannot be parsed, but it clearly assigns x, so line 3 must not
	// also report that x has no value.
	_, diags := Compile("x Entero;\nx = 2 % 3;\nMensaje.Texto(x);")
	want := []string{"Error sintáctico en línea 2, columna 7"}
	if got := messages(diags); !reflect.DeepEqual(got, want) {
		t.Errorf("diagnostics:\n got: %q\nwant: %q", got, want)
	}
}

func TestBrokenBlockLinesDoNotCascade(t *testing.T) {
	// Each line replaces the header of a complete Si that gives x a value in
	// both branches. Only that line must have an error.
	for _, header := range []string{
		"Si (1 ? 2) {", "Si (x == ) {", "Si x > 1 {", "Si (verdadero)", "Si () {",
	} {
		_, diags := Compile("x Entero;\n" + header + "\n  x = 1;\n} Sino {\n  x = 2;\n}\nMensaje.Texto(x);")
		if len(diags) != 1 || diags[0].Pos.Line != 2 {
			t.Errorf("%q: diagnostics = %q, want one error in line 2", header, messages(diags))
		}
	}

	_, diags := Compile("Si (verdadero) {\n} Sino Si (%) {\n} Sino {\n}\nMensaje.Texto(\"{\";")
	want := []string{"Error sintáctico en línea 2, columna 12", "Error sintáctico en línea 5, columna 18"}
	if got := messages(diags); !reflect.DeepEqual(got, want) {
		t.Errorf("diagnostics:\n got: %q\nwant: %q", got, want)
	}
}

func TestCompileKeepsSyntaxErrorPosition(t *testing.T) {
	_, diags := Compile("x Entero;\nx = 1 +;")
	if len(diags) != 1 {
		t.Fatalf("got %d diagnostics, want 1: %q", len(diags), messages(diags))
	}
	d := diags[0]
	if d.Kind != diag.Syntax || d.Pos != (token.Pos{Line: 2, Column: 8}) {
		t.Errorf("diagnostic = %+v, want a syntax error at 2:8", d)
	}
}

func TestColumnsCountTheIndentation(t *testing.T) {
	src := string(rune(byteOrderMark)) + strings.Join([]string{
		"  x Texto",               // 1: missing semicolon, after the BOM
		"\tx Entero;",             // 2: a tab counts as one character
		"    x = \"veinte\";",     // 3: type error
		"    x = 2 % 3;",          // 4: lexical error
		"  Mensaje.Texto(falta);", // 5: undefined variable
	}, "\n")

	_, diags := Compile(src)
	want := []string{
		"Error sintáctico en línea 1, columna 10",
		"Error en línea 3, columna 9: Tipos incompatibles",
		"Error sintáctico en línea 4, columna 11",
		"Error en línea 5, columna 17: Variable 'falta' no definida",
	}
	if got := messages(diags); !reflect.DeepEqual(got, want) {
		t.Errorf("diagnostics:\n got: %q\nwant: %q", got, want)
	}
}

func TestCompileWhitespaceAndLineEndings(t *testing.T) {
	tests := []struct {
		name string
		src  string
	}{
		{"windows line endings", "x Entero;\r\nx = 1;\r\nMensaje.Texto(x);\r\n"},
		{"byte order mark", string(rune(byteOrderMark)) + "x Entero;\nx = 1;\nMensaje.Texto(x);"},
		{"indentation and blank lines", "\n   x Entero;\n\n\tx = 1;\n  \nMensaje.Texto(x);  \n\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			prog, diags := Compile(tt.src)
			if len(diags) > 0 {
				t.Fatalf("unexpected diagnostics: %q", messages(diags))
			}
			if len(prog.Stmts) != 3 {
				t.Errorf("got %d statements, want 3", len(prog.Stmts))
			}
		})
	}
}

func TestCompileEmptySource(t *testing.T) {
	prog, diags := Compile("")
	if len(diags) != 0 || len(prog.Stmts) != 0 {
		t.Errorf("Compile(\"\") = %d statements, %q; want nothing", len(prog.Stmts), messages(diags))
	}
}
