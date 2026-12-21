package interpreter

// This file reads captured values and prints numbers.

import (
	"math"
	"regexp"
	"strconv"
	"strings"

	"github.com/HeymerDev/costenol/v2/internal/ast"
)

var (
	intInput  = regexp.MustCompile(`^[+-]?\d+$`)
	realInput = regexp.MustCompile(`^[+-]?(\d+(\.\d*)?|\.\d+)$`)
)

// parseInput converts a line typed by the user to a value of type typ.
// valid is false when the line is not a value of that type, so the
// interpreter asks again. Spaces around numbers are ignored.
func parseInput(line string, typ ast.Type) (v Value, valid bool) {
	switch typ {
	case ast.TypeInt:
		s := strings.TrimSpace(line)
		if !intInput.MatchString(s) {
			return nil, false
		}
		n, err := strconv.ParseInt(s, 10, 64)
		return n, err == nil
	case ast.TypeReal:
		s := strings.TrimSpace(line)
		if !realInput.MatchString(s) {
			return nil, false
		}
		f, err := strconv.ParseFloat(s, 64)
		return f, err == nil
	case ast.TypeBool:
		return line == "verdadero", true
	}
	return line, true
}

// inputName is the type named in "Debes escribir un ..." when a captured
// value is invalid.
func inputName(typ ast.Type) string {
	return string(typ)
}

func formatInt(n int64) string { return strconv.FormatInt(n, 10) }

// formatReal prints a Real. It always shows a decimal part, so a Real and
// an Entero look different: 10.0 → "10.0", 2.5 → "2.5" (quirk R5 in the
// spec, fixed). Other digits follow the shortest exact representation:
// 0.1 + 0.2 → "0.30000000000000004". Very large or small values use an
// exponent: 1e21 → "1e+21", 1.5e-7 → "1.5e-7".
func formatReal(f float64) string {
	switch {
	case math.IsNaN(f):
		return "NaN"
	case math.IsInf(f, 1):
		return "Infinity"
	case math.IsInf(f, -1):
		return "-Infinity"
	case f == 0:
		return "0.0" // also -0
	}

	if abs := math.Abs(f); abs >= 1e-6 && abs < 1e21 {
		s := strconv.FormatFloat(f, 'f', -1, 64)
		if !strings.Contains(s, ".") {
			s += ".0"
		}
		return s
	}

	// Go writes "1.5e-07"; Costeñol writes "1.5e-7".
	mantissa, exp, _ := strings.Cut(strconv.FormatFloat(f, 'e', -1, 64), "e")
	sign, digits := exp[:1], strings.TrimLeft(exp[1:], "0")
	if digits == "" {
		digits = "0"
	}
	return mantissa + "e" + sign + digits
}
