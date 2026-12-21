package diag

import (
	"testing"

	"github.com/HeymerDev/costenol/v2/internal/token"
)

func TestString(t *testing.T) {
	pos := token.Pos{Line: 4, Column: 9}
	tests := []struct {
		name string
		d    Diagnostic
		want string
	}{
		{
			name: "semantic error prints its message",
			d:    Errorf(pos, "Variable '%s' no definida", "x"),
			want: "Error en línea 4, columna 9: Variable 'x' no definida",
		},
		{
			name: "syntax error hides the internal detail",
			d:    SyntaxError(pos, "expected ';'"),
			want: "Error sintáctico en línea 4, columna 9",
		},
		{
			name: "an unknown column is left out",
			d:    Errorf(token.Pos{Line: 2}, "Tipos incompatibles"),
			want: "Error en línea 2: Tipos incompatibles",
		},
		{
			name: "an unknown column is left out of syntax errors too",
			d:    SyntaxError(token.Pos{Line: 2}, "x"),
			want: "Error sintáctico en línea 2",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.d.String(); got != tt.want {
				t.Errorf("String() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestConstructorsKeepPosition(t *testing.T) {
	pos := token.Pos{Line: 2, Column: 5}
	if d := Errorf(pos, "x"); d.Pos != pos || d.Kind != Semantic {
		t.Errorf("Errorf = %+v, want Semantic at %v", d, pos)
	}
	if d := SyntaxError(pos, "x"); d.Pos != pos || d.Kind != Syntax {
		t.Errorf("SyntaxError = %+v, want Syntax at %v", d, pos)
	}
}
