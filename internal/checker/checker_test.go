package checker

import (
	"reflect"
	"testing"

	"github.com/HeymerDev/costenol/v2/internal/lexer"
	"github.com/HeymerDev/costenol/v2/internal/parser"
	"github.com/HeymerDev/costenol/v2/internal/token"
)

// checkProgram parses and checks each line in order (line numbers start at
// 1) and returns the printed diagnostics.
func checkProgram(t *testing.T, lines ...string) []string {
	t.Helper()
	table := NewSymbolTable()
	var got []string
	for i, src := range lines {
		toks, err := lexer.Tokenize(i+1, src)
		if err != nil {
			t.Fatalf("line %d %q: lexer error: %v", i+1, src, err)
		}
		stmt, err := parser.ParseLine(toks)
		if err != nil {
			t.Fatalf("line %d %q: parser error: %v", i+1, src, err)
		}
		for _, d := range Check(stmt, table) {
			got = append(got, d.String())
		}
	}
	return got
}

func TestCheck(t *testing.T) {
	tests := []struct {
		name  string
		lines []string
		want  []string
	}{
		{
			name: "valid program",
			lines: []string{
				"edad Entero;", "precio Real;", "nombre Texto;", "activo Logico;",
				"edad = 18;", "precio = 10.5;", `nombre = "Heymer";`, "activo = verdadero;",
				"edad = Captura.Entero();", "edad = edad + 1;", "precio = precio * 2.5;",
				"precio = edad * 2;", "edad = (edad - 3) / 2;", "edad = -5;",
				`Mensaje.Texto("Hola ", nombre, " ", edad);`,
			},
			want: nil,
		},
		{
			name:  "duplicate declaration, even with another type",
			lines: []string{"x Entero;", "x Texto;"},
			want:  []string{"Error en línea 2, columna 1: La variable 'x' ya fue declarada"},
		},
		{
			name:  "variables must be declared before use",
			lines: []string{"x = 5;", "x Entero;", "x = z;", "Mensaje.Texto(w);", "y = Captura.Texto();"},
			want: []string{
				"Error en línea 1, columna 1: Variable 'x' no definida",
				"Error en línea 3, columna 5: Variable 'z' no definida",
				"Error en línea 4, columna 15: Variable 'w' no definida",
				"Error en línea 5, columna 1: Variable 'y' no definida",
			},
		},
		{
			name:  "Mensaje.Texto reports only the first undefined variable",
			lines: []string{`Mensaje.Texto(a, "-", b);`},
			want:  []string{"Error en línea 1, columna 15: Variable 'a' no definida"},
		},
		{
			name:  "capture of another type",
			lines: []string{"e Entero;", "e = Captura.Texto();"},
			want:  []string{"Error en línea 2, columna 13: La captura no corresponde al tipo 'Entero'"},
		},
		{
			name: "literal or variable of another type",
			lines: []string{
				"e Entero;", "r Real;", "t Texto;", "l Logico;",
				`e = "texto";`, "t = 5;", "l = 3.5;", "e = verdadero;", "e = 2.5;",
			},
			want: []string{
				"Error en línea 5, columna 5: Tipos incompatibles",
				"Error en línea 6, columna 5: Tipos incompatibles",
				"Error en línea 7, columna 5: Tipos incompatibles",
				"Error en línea 8, columna 5: Tipos incompatibles",
				"Error en línea 9, columna 5: Tipos incompatibles",
			},
		},
		{
			name: "text and logical values in operations",
			lines: []string{
				"t Texto;", "e Entero;", "l Logico;",
				`e = 1 + "a";`, "e = t + 1;", "e = l * 2;", "t = e + 1;",
			},
			want: []string{
				"Error en línea 4, columna 9: No se puede usar Texto en operaciones matemáticas",
				"Error en línea 5, columna 5: Variable 't' incompatible en operación matemática",
				"Error en línea 6, columna 5: Variable 'l' incompatible en operación matemática",
				"Error en línea 7, columna 5: No se puede asignar operación matemática a 'Texto'",
			},
		},
		{
			name:  "one operation can report several errors, in source order",
			lines: []string{"t Texto;", "l Logico;", "l = t + x + t;"},
			want: []string{
				"Error en línea 3, columna 5: Variable 't' incompatible en operación matemática",
				"Error en línea 3, columna 9: Variable 'x' no definida",
				"Error en línea 3, columna 13: Variable 't' incompatible en operación matemática",
				"Error en línea 3, columna 5: No se puede asignar operación matemática a 'Logico'",
			},
		},
		{
			name:  "an operation with a Real does not fit in an Entero (quirk R8, fixed)",
			lines: []string{"r Real;", "e Entero;", "r = 1.5;", "e = r * 3;", "e = 2 * 1.5;"},
			want: []string{
				"Error en línea 4, columna 5: Tipos incompatibles",
				"Error en línea 5, columna 5: Tipos incompatibles",
			},
		},
		{
			name:  "dividing two Enteros gives an Entero (quirk R1, fixed)",
			lines: []string{"x Entero;", "x = 5 / 2;"},
			want:  nil,
		},
		{
			name:  "a parenthesized literal is an operation",
			lines: []string{"r Real;", "r = (5);"},
			want:  nil,
		},
		{
			name: "a variable without a value cannot be used (quirk R4, fixed)",
			lines: []string{
				"x Entero;", "y Entero;", "t Texto;",
				"Mensaje.Texto(x);", "y = x;", "y = x + 1;", "x = x * 2;", `Mensaje.Texto("t: ", t);`,
			},
			want: []string{
				"Error en línea 4, columna 15: La variable 'x' no tiene valor",
				"Error en línea 5, columna 5: La variable 'x' no tiene valor",
				"Error en línea 6, columna 5: La variable 'x' no tiene valor",
				"Error en línea 7, columna 5: La variable 'x' no tiene valor",
				"Error en línea 8, columna 22: La variable 't' no tiene valor",
			},
		},
		{
			name: "assignments and captures give a value",
			lines: []string{
				"x Entero;", "y Entero;", "x = 1;", "y = Captura.Entero();", "x = x + y;", "Mensaje.Texto(x, y);",
			},
			want: nil,
		},
		{
			name:  "an assignment with an error still gives a value, to avoid more errors",
			lines: []string{"x Entero;", `x = "uno";`, "Mensaje.Texto(x);"},
			want:  []string{"Error en línea 2, columna 5: Tipos incompatibles"},
		},
		{
			name:  "an Entero can be stored in a Real (quirk R10, fixed)",
			lines: []string{"r Real;", "e Entero;", "r = 10;", "e = 3;", "r = e;"},
			want:  nil,
		},
		{
			name: "reserved words cannot be variable names (quirk R11, fixed)",
			lines: []string{
				"verdadero Entero;", "Mensaje Real;", "Entero Texto;", "x Logico;",
				"falso = 3;", "x = Captura.Logico();", "Mensaje.Texto(Texto);", "x = Real;",
			},
			want: []string{
				"Error en línea 1, columna 1: 'verdadero' es una palabra reservada",
				"Error en línea 2, columna 1: 'Mensaje' es una palabra reservada",
				"Error en línea 3, columna 1: 'Entero' es una palabra reservada",
				"Error en línea 5, columna 1: 'falso' es una palabra reservada",
				"Error en línea 7, columna 15: 'Texto' es una palabra reservada",
				"Error en línea 8, columna 5: 'Real' es una palabra reservada",
			},
		},
		{
			name:  "verdadero and falso cannot be used in operations",
			lines: []string{"e Entero;", "e = 1 + falso;"},
			want:  []string{"Error en línea 2, columna 9: No se puede usar Logico en operaciones matemáticas"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := checkProgram(t, tt.lines...); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("diagnostics:\n got: %q\nwant: %q", got, tt.want)
			}
		})
	}
}

func TestCheckPointsAtTheOffendingName(t *testing.T) {
	table := NewSymbolTable()
	toks, _ := lexer.Tokenize(1, "x Entero;")
	stmt, _ := parser.ParseLine(toks)
	Check(stmt, table)

	toks, _ = lexer.Tokenize(2, "x = 1 + falta;")
	stmt, _ = parser.ParseLine(toks)
	diags := Check(stmt, table)

	if len(diags) != 1 {
		t.Fatalf("got %d diagnostics, want 1: %v", len(diags), diags)
	}
	if want := (token.Pos{Line: 2, Column: 9}); diags[0].Pos != want {
		t.Errorf("diagnostic position = %v, want %v", diags[0].Pos, want)
	}
}

func TestLookup(t *testing.T) {
	table := NewSymbolTable()
	toks, _ := lexer.Tokenize(1, "n Real;")
	stmt, _ := parser.ParseLine(toks)
	Check(stmt, table)

	if typ, ok := table.Lookup("n"); !ok || typ != "Real" {
		t.Errorf(`Lookup("n") = %q, %v; want "Real", true`, typ, ok)
	}
	if _, ok := table.Lookup("m"); ok {
		t.Error(`Lookup("m") should not find an undeclared variable`)
	}
}
