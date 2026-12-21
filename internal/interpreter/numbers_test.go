package interpreter

import (
	"math"
	"testing"

	"github.com/HeymerDev/costenol/v2/internal/ast"
)

func TestParseInput(t *testing.T) {
	tests := []struct {
		typ   ast.Type
		in    string
		want  Value
		valid bool
	}{
		// Entero
		{ast.TypeInt, "17", int64(17), true},
		{ast.TypeInt, "  42  ", int64(42), true},
		{ast.TypeInt, "-8", int64(-8), true},
		{ast.TypeInt, "+3", int64(3), true},
		{ast.TypeInt, "007", int64(7), true},
		{ast.TypeInt, "12abc", nil, false},
		{ast.TypeInt, "12.5", nil, false},
		{ast.TypeInt, "abc", nil, false},
		{ast.TypeInt, "", nil, false},
		{ast.TypeInt, "0x1A", nil, false},
		{ast.TypeInt, "99999999999999999999", nil, false}, // out of range

		// Real
		{ast.TypeReal, "3.75", 3.75, true},
		{ast.TypeReal, " -0.5 ", -0.5, true},
		{ast.TypeReal, "5", 5.0, true},
		{ast.TypeReal, "5.", 5.0, true},
		{ast.TypeReal, ".5", 0.5, true},
		{ast.TypeReal, "2.5xyz", nil, false},
		{ast.TypeReal, "1e3", nil, false},
		{ast.TypeReal, "Infinity", nil, false},
		{ast.TypeReal, "NaN", nil, false},
		{ast.TypeReal, "", nil, false},

		// Logico and Texto accept any line
		{ast.TypeBool, "verdadero", true, true},
		{ast.TypeBool, "si", false, true},
		{ast.TypeText, " hola costa ", " hola costa ", true},
		{ast.TypeText, "", "", true},
	}
	for _, tt := range tests {
		got, valid := parseInput(tt.in, tt.typ)
		if valid != tt.valid || (valid && got != tt.want) {
			t.Errorf("parseInput(%q, %s) = %#v, %v; want %#v, %v", tt.in, tt.typ, got, valid, tt.want, tt.valid)
		}
	}
}

func TestFormatReal(t *testing.T) {
	// Go folds 0.1 + 0.2 exactly at compile time; adding at run time gives
	// the float64 result a Costeñol program gets.
	tenth := 0.1
	tests := []struct {
		in   float64
		want string
	}{
		{10, "10.0"},
		{10.5, "10.5"},
		{-4, "-4.0"},
		{2.5, "2.5"},
		{tenth + 0.2, "0.30000000000000004"},
		{0, "0.0"},
		{math.Copysign(0, -1), "0.0"},
		{0.000001, "0.000001"},
		{1.5e-7, "1.5e-7"},
		{1e20, "100000000000000000000.0"},
		{1e21, "1e+21"},
		{-2.5e25, "-2.5e+25"},
		{math.Inf(1), "Infinity"},
		{math.Inf(-1), "-Infinity"},
		{math.NaN(), "NaN"},
	}
	for _, tt := range tests {
		if got := formatReal(tt.in); got != tt.want {
			t.Errorf("formatReal(%v) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestFormatInt(t *testing.T) {
	for in, want := range map[int64]string{0: "0", 18: "18", -7: "-7"} {
		if got := formatInt(in); got != want {
			t.Errorf("formatInt(%d) = %q, want %q", in, got, want)
		}
	}
}
