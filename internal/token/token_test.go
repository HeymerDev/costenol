package token

import "testing"

func TestKindString(t *testing.T) {
	tests := []struct {
		kind Kind
		want string
	}{
		{Ident, "identifier"},
		{Int, "integer"},
		{Semicolon, "';'"},
		{Slash, "'/'"},
		{Kind(99), "Kind(99)"},
		{Kind(-1), "Kind(-1)"},
	}
	for _, tt := range tests {
		if got := tt.kind.String(); got != tt.want {
			t.Errorf("Kind(%d).String() = %q, want %q", int(tt.kind), got, tt.want)
		}
	}
}

func TestEveryKindHasAName(t *testing.T) {
	for k := Illegal; k <= Not; k++ {
		if kindNames[k] == "" {
			t.Errorf("Kind(%d) has no name", int(k))
		}
	}
}

func TestIsOperator(t *testing.T) {
	for _, k := range []Kind{Plus, Minus, Star, Slash} {
		if !k.IsOperator() {
			t.Errorf("%s should be an operator", k)
		}
	}
	for _, k := range []Kind{Ident, Assign, LParen, Semicolon} {
		if k.IsOperator() {
			t.Errorf("%s should not be an operator", k)
		}
	}
}

func TestTokenString(t *testing.T) {
	tok := Token{Kind: Text, Lit: "hola", Pos: Pos{Line: 3, Column: 15}}
	if got, want := tok.String(), `3:15 text "hola"`; got != want {
		t.Errorf("Token.String() = %q, want %q", got, want)
	}
}
