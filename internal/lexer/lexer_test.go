package lexer

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/HeymerDev/costenol/v2/internal/token"
)

// compact renders tokens as "kind(lit)@column" so expectations stay short.
func compact(toks []token.Token) string {
	parts := make([]string, len(toks))
	for i, t := range toks {
		parts[i] = fmt.Sprintf("%s(%s)@%d", t.Kind, t.Lit, t.Pos.Column)
	}
	return strings.Join(parts, " ")
}

func TestTokenize(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want string
	}{
		{
			name: "declaration",
			src:  "edad Entero;",
			want: "identifier(edad)@1 identifier(Entero)@6 ';'(;)@12",
		},
		{
			name: "extra spaces are ignored",
			src:  "x  Entero ;",
			want: "identifier(x)@1 identifier(Entero)@4 ';'(;)@11",
		},
		{
			name: "capture",
			src:  "n=Captura.Entero();",
			want: "identifier(n)@1 '='(=)@2 identifier(Captura)@3 '.'(.)@10 identifier(Entero)@11 '('(()@17 ')'())@18 ';'(;)@19",
		},
		{
			name: "text with a comma inside",
			src:  `Mensaje.Texto("Hola, mundo", x);`,
			want: `identifier(Mensaje)@1 '.'(.)@8 identifier(Texto)@9 '('(()@14 text(Hola, mundo)@15 ','(,)@28 identifier(x)@30 ')'())@31 ';'(;)@32`,
		},
		{
			name: "empty text",
			src:  `t = "";`,
			want: "identifier(t)@1 '='(=)@3 text()@5 ';'(;)@7",
		},
		{
			name: "arithmetic operators",
			src:  "r = (a + 2) * -b / 4 - 1;",
			want: "identifier(r)@1 '='(=)@3 '('(()@5 identifier(a)@6 '+'(+)@8 integer(2)@10 ')'())@11 '*'(*)@13 '-'(-)@15 identifier(b)@16 '/'(/)@18 integer(4)@20 '-'(-)@22 integer(1)@24 ';'(;)@25",
		},
		{
			name: "integer and real literals",
			src:  "10 10.5 0.25",
			want: "integer(10)@1 real(10.5)@4 real(0.25)@9",
		},
		{
			name: "a dot without digits after it is not part of the number",
			src:  "1.",
			want: "integer(1)@1 '.'(.)@2",
		},
		{
			name: "identifier with digits",
			src:  "num1 x2y",
			want: "identifier(num1)@1 identifier(x2y)@6",
		},
		{
			name: "identifier may start with ñ",
			src:  "ñame Entero;",
			want: "identifier(ñame)@1 identifier(Entero)@6 ';'(;)@12",
		},
		{
			name: "ñ in any position (quirk R2, fixed)",
			src:  "año Ñandu2",
			want: "identifier(año)@1 identifier(Ñandu2)@5",
		},
		{
			name: "columns count characters, not bytes",
			src:  `"ñandú" x`,
			want: "text(ñandú)@1 identifier(x)@9",
		},
		{
			name: "comparisons",
			src:  "a==b!=c<d<=e>f>=1",
			want: "identifier(a)@1 '=='(==)@2 identifier(b)@4 '!='(!=)@5 identifier(c)@7 '<'(<)@8 identifier(d)@9 '<='(<=)@10 identifier(e)@12 '>'(>)@13 identifier(f)@14 '>='(>=)@15 integer(1)@17",
		},
		{
			name: "block",
			src:  "} Sino {",
			want: "'}'(})@1 identifier(Sino)@3 '{'({)@8",
		},
		{
			name: "empty line",
			src:  "",
			want: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			toks, err := Tokenize(1, tt.src)
			if err != nil {
				t.Fatalf("Tokenize(%q) returned error: %v", tt.src, err)
			}
			if got := compact(toks); got != tt.want {
				t.Errorf("Tokenize(%q)\n got: %s\nwant: %s", tt.src, got, tt.want)
			}
		})
	}
}

func TestTokenizeSetsLine(t *testing.T) {
	toks, err := Tokenize(7, "x = 1;")
	if err != nil {
		t.Fatal(err)
	}
	for _, tok := range toks {
		if tok.Pos.Line != 7 {
			t.Errorf("token %v has line %d, want 7", tok, tok.Pos.Line)
		}
	}
}

func TestTokenizeErrors(t *testing.T) {
	tests := []struct {
		name    string
		src     string
		wantCol int
		wantMsg string
	}{
		{"unterminated text", `t = "hola;`, 5, "unterminated text literal"},
		{"percent is not an operator", "y = 7 % 3;", 7, `unexpected character '%'`},
		{"exclamation mark alone", "z = !a;", 5, `unexpected character '!'`},
		{"accented letter", "canción Texto;", 6, `unexpected character 'ó'`},
		{"underscore", "mi_var Entero;", 3, `unexpected character '_'`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			toks, err := Tokenize(3, tt.src)
			if err == nil {
				t.Fatalf("Tokenize(%q) = %s, want an error", tt.src, compact(toks))
			}
			var lexErr *Error
			if !errors.As(err, &lexErr) {
				t.Fatalf("error has type %T, want *lexer.Error", err)
			}
			want := token.Pos{Line: 3, Column: tt.wantCol}
			if lexErr.Pos != want || lexErr.Msg != tt.wantMsg {
				t.Errorf("error = %v, want %s: %s", lexErr, want, tt.wantMsg)
			}
		})
	}
}
