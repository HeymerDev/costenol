package parser

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/HeymerDev/costenol/v2/internal/ast"
	"github.com/HeymerDev/costenol/v2/internal/lexer"
	"github.com/HeymerDev/costenol/v2/internal/token"
)

// sexpr renders a statement as an S-expression so tests can compare whole
// trees in one line.
func sexpr(s ast.Stmt) string {
	switch n := s.(type) {
	case *ast.Declaration:
		return fmt.Sprintf("(decl %s %s)", n.Name, n.Type)
	case *ast.Capture:
		return fmt.Sprintf("(capture %s %s)", n.Name, n.Type)
	case *ast.Print:
		args := make([]string, len(n.Args))
		for i, a := range n.Args {
			if a.IsVar {
				args[i] = a.Value
			} else {
				args[i] = fmt.Sprintf("%q", a.Value)
			}
		}
		return fmt.Sprintf("(print %s)", strings.Join(args, " "))
	case *ast.Assignment:
		return fmt.Sprintf("(= %s %s)", n.Name, exprString(n.Value))
	case *ast.IfHeader:
		return fmt.Sprintf("(si %s)", exprString(n.Cond))
	case *ast.ElseHeader:
		cond := ""
		if n.Cond != nil {
			cond = " " + exprString(n.Cond)
		}
		return fmt.Sprintf("(sino closes=%v%s)", n.Closes, cond)
	case *ast.BlockEnd:
		return "(end)"
	}
	return fmt.Sprintf("%T", s)
}

func exprString(e ast.Expr) string {
	switch n := e.(type) {
	case *ast.IntLit:
		return fmt.Sprintf("int:%v", n.Value)
	case *ast.RealLit:
		return fmt.Sprintf("real:%v", n.Value)
	case *ast.TextLit:
		return fmt.Sprintf("%q", n.Value)
	case *ast.BoolLit:
		return fmt.Sprintf("bool:%v", n.Value)
	case *ast.Ident:
		return n.Name
	case *ast.Unary:
		if n.Op == token.Not {
			return fmt.Sprintf("(No %s)", exprString(n.X))
		}
		return fmt.Sprintf("(neg %s)", exprString(n.X))
	case *ast.Binary:
		return fmt.Sprintf("(%s %s %s)", strings.Trim(n.Op.String(), "'"), exprString(n.X), exprString(n.Y))
	case *ast.Paren:
		return fmt.Sprintf("(paren %s)", exprString(n.X))
	}
	return fmt.Sprintf("%T", e)
}

func parse(t *testing.T, src string) (ast.Stmt, error) {
	t.Helper()
	toks, err := lexer.Tokenize(1, src)
	if err != nil {
		t.Fatalf("lexer.Tokenize(%q): %v", src, err)
	}
	return ParseLine(toks)
}

func TestParseLine(t *testing.T) {
	tests := []struct {
		src  string
		want string
	}{
		// Declarations
		{"edad Entero;", "(decl edad Entero)"},
		{"x  Logico ;", "(decl x Logico)"},
		{"ñame Texto;", "(decl ñame Texto)"},
		{"verdadero Entero;", "(decl verdadero Entero)"},
		{"Mensaje Real;", "(decl Mensaje Real)"},

		// Captures
		{"n = Captura.Entero();", "(capture n Entero)"},
		{"t=Captura.Texto();", "(capture t Texto)"},

		// Print
		{`Mensaje.Texto("Hola mundo");`, `(print "Hola mundo")`},
		{`Mensaje.Texto("Hola, mundo");`, `(print "Hola, mundo")`},
		{`Mensaje.Texto("edad=", edad, " fin");`, `(print "edad=" edad " fin")`},
		{`Mensaje.Texto(ñame);`, `(print ñame)`},
		{`Mensaje.Texto(z) ;`, `(print z)`},

		// Assignments with a single value
		{"x = 5;", "(= x int:5)"},
		{"x = 10.5;", "(= x real:10.5)"},
		{`x = "hola";`, `(= x "hola")`},
		{"x = verdadero;", "(= x bool:true)"},
		{"x = falso;", "(= x bool:false)"},
		{"x = y;", "(= x y)"},
		{"verdadero = 3;", "(= verdadero int:3)"},
		{"z = 1 ;", "(= z int:1)"},

		// Operations
		{"r = a + b * 2;", "(= r (+ a (* b int:2)))"},
		{"r = a - b - c;", "(= r (- (- a b) c))"},
		{"r = a / b * c;", "(= r (* (/ a b) c))"},
		{"r = (a + b) * 2;", "(= r (* (paren (+ a b)) int:2))"},
		{"r = -5;", "(= r (neg int:5))"},
		{"r = - -a;", "(= r (neg (neg a)))"},
		{"r = a * -b;", "(= r (* a (neg b)))"},
		{"r = (5);", "(= r (paren int:5))"},
		{`e = 1 + "a";`, `(= e (+ int:1 "a"))`},
		// Comparisons and logical operators
		{"b = x + 1 >= y * 2;", "(= b (>= (+ x int:1) (* y int:2)))"},
		{"b = a O b Y No c;", "(= b (O a (Y b (No c))))"},
		{"b = No x == 1;", "(= b (No (== x int:1)))"},
		{"b = No No a;", "(= b (No (No a)))"},
		{"b = (a O b) Y c != 1;", "(= b (Y (paren (O a b)) (!= c int:1)))"},

		// Blocks
		{"Si (edad >= 18) {", "(si (>= edad int:18))"},
		{"  Si(verdadero){", "(si bool:true)"},
		{"} Sino {", "(sino closes=true)"},
		{"Sino {", "(sino closes=false)"},
		{"} Sino Si (a == b) {", "(sino closes=true (== a b))"},
		{"}", "(end)"},

		{"x = verdadero + 1;", "(= x (+ bool:true int:1))"},
		{"ñame = 5;", "(= ñame int:5)"},
		{"x = ñame + año;", "(= x (+ ñame año))"},
	}

	for _, tt := range tests {
		t.Run(tt.src, func(t *testing.T) {
			stmt, err := parse(t, tt.src)
			if err != nil {
				t.Fatalf("ParseLine(%q) returned error: %v", tt.src, err)
			}
			if got := sexpr(stmt); got != tt.want {
				t.Errorf("ParseLine(%q)\n got: %s\nwant: %s", tt.src, got, tt.want)
			}
		})
	}
}

func TestParseLineKeepsPositions(t *testing.T) {
	stmt, err := parse(t, `  total = base + extra;`)
	if err != nil {
		t.Fatal(err)
	}
	a := stmt.(*ast.Assignment)
	if a.NamePos != (token.Pos{Line: 1, Column: 3}) {
		t.Errorf("NamePos = %v, want 1:3", a.NamePos)
	}
	extra := a.Value.(*ast.Binary).Y.(*ast.Ident)
	if extra.Pos != (token.Pos{Line: 1, Column: 18}) {
		t.Errorf("position of 'extra' = %v, want 1:18", extra.Pos)
	}
}

func TestParseLineErrors(t *testing.T) {
	tests := []struct {
		src     string
		wantCol int
		wantMsg string
	}{
		// Statement shape
		{"x", 2, "incomplete statement"},
		{"x;", 2, "unexpected ';'"},
		{"5 = x;", 1, "expected a statement"},
		{"esto no es nada;", 6, "expected a type (Entero, Real, Texto or Logico)"},

		// Missing or extra tokens at the end
		{"x Entero", 9, "expected ';'"},
		{"x = 5", 6, "expected ';'"},
		{`Mensaje.Texto("a")`, 19, "expected ';'"},
		{"x Entero; y Entero;", 11, "unexpected token after ';'"},

		// Mensaje.Texto
		{"Mensaje.Texto();", 15, "expected a text or a variable"},
		{`Mensaje.Texto("a", );`, 20, "expected a text or a variable"},
		{`Mensaje.Texto("a",, x);`, 19, "expected a text or a variable"},
		{"Mensaje.Texto(5);", 15, "expected a text or a variable"},
		{`Mensaje.Imprimir("a");`, 9, "expected 'Texto'"},

		// Captura
		{"x = Captura.Entero(5);", 20, "expected ')'"},
		{"x = Captura.Numero();", 13, "expected a type (Entero, Real, Texto or Logico)"},
		{"x = Captura;", 12, "expected '.'"},
		{"x = 1 + Captura.Entero();", 9, "Captura can only be used alone: x = Captura.Tipo();"},

		// Expressions
		{"x = (1 + 2;", 11, "expected ')'"},
		{"x = 1 + 2);", 10, "expected ';'"},
		{"x = 2 * * 3;", 9, "expected a value, found '*'"},
		{"b = 1 < 2 < 3;", 11, "expected ';'"},
		{"b = a Y;", 8, "expected a value, found ';'"},

		// Blocks
		{"Si edad > 1 {", 4, "expected a type (Entero, Real, Texto or Logico)"},
		{"Si (edad = 1) {", 10, "expected ')'"},
		{"Si (a)", 7, "expected '{'"},
		{"Si (a) { x = 1; }", 10, "the block must start on the next line"},
		{"Si () {", 5, "expected a value, found ')'"},
		{"} Sino (a) {", 8, "expected '{'"},
		{"};", 2, "unexpected token after '}'"},

		{"x = ;", 5, "expected a value, found ';'"},
		{"x = 99999999999999999999;", 5, `integer out of range "99999999999999999999"`},
	}

	for _, tt := range tests {
		t.Run(tt.src, func(t *testing.T) {
			stmt, err := parse(t, tt.src)
			if err == nil {
				t.Fatalf("ParseLine(%q) = %s, want an error", tt.src, sexpr(stmt))
			}
			var perr *Error
			if !errors.As(err, &perr) {
				t.Fatalf("error has type %T, want *parser.Error", err)
			}
			if perr.Pos.Column != tt.wantCol || perr.Msg != tt.wantMsg {
				t.Errorf("ParseLine(%q) error = %q at column %d, want %q at column %d",
					tt.src, perr.Msg, perr.Pos.Column, tt.wantMsg, tt.wantCol)
			}
		})
	}
}

func TestParseLineEmpty(t *testing.T) {
	if _, err := ParseLine(nil); err == nil {
		t.Error("ParseLine(nil) should return an error")
	}
}
