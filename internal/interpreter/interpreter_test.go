package interpreter

import (
	"errors"
	"strings"
	"testing"

	"github.com/HeymerDev/costenol/v2/internal/compiler"
)

// run compiles src, runs it with the given input and returns the output.
func run(t *testing.T, src, input string) string {
	t.Helper()
	prog, diags := compiler.Compile(src)
	if len(diags) > 0 {
		t.Fatalf("compile errors: %v", diags)
	}
	var out strings.Builder
	if err := New(strings.NewReader(input), &out).Run(prog); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	return out.String()
}

func lines(ls ...string) string { return strings.Join(ls, "\n") }

func TestRun(t *testing.T) {
	tests := []struct {
		name  string
		src   string
		input string
		want  string
	}{
		{
			name: "print texts and variables of every type",
			src: lines(
				"e Entero;", "r Real;", "t Texto;", "l Logico;", "f Logico;",
				"e = 18;", "r = 10.5;", `t = "Heymer";`, "l = verdadero;", "f = falso;",
				`Mensaje.Texto("e=", e, " r=", r, " t=", t, " l=", l, " f=", f);`,
			),
			want: "e=18 r=10.5 t=Heymer l=verdadero f=falso\n",
		},
		{
			name: "copy a variable",
			src:  lines("a Entero;", "b Entero;", "a = 42;", "b = a;", "a = 1;", "Mensaje.Texto(a, b);"),
			want: "142\n",
		},
		{
			name: "arithmetic with precedence, parentheses and unary minus",
			src: lines(
				"a Entero;", "b Entero;", "r Entero;", "a = 10;", "b = 3;",
				"r = a + b * 2;", `Mensaje.Texto(r);`,
				"r = (a + b) * 2;", `Mensaje.Texto(r);`,
				"r = a - b - 1;", `Mensaje.Texto(r);`,
				"r = -a + -(-b);", `Mensaje.Texto(r);`,
			),
			want: "16\n26\n6\n-7\n",
		},
		{
			name: "a variable that contains another variable's name (quirk R6, fixed)",
			src:  lines("a Entero;", "ab Entero;", "r Entero;", "a = 1;", "ab = 10;", "r = a + ab;", "Mensaje.Texto(r);"),
			want: "11\n",
		},
		{
			name: "dividing two Enteros truncates toward zero (quirk R1, fixed)",
			src:  lines("x Entero;", "y Entero;", "x = 5 / 2;", "y = -7 / 2;", `Mensaje.Texto(x, " ", y);`),
			want: "2 -3\n",
		},
		{
			name: "a Real on either side gives a Real",
			src:  lines("r Real;", "e Entero;", "e = 5;", "r = e / 2.0;", "Mensaje.Texto(r);", "r = 2.5 * 2;", "Mensaje.Texto(r);"),
			want: "2.5\n5.0\n",
		},
		{
			name: "an Entero operation stored in a Real becomes a Real",
			src:  lines("r Real;", "r = 7 / 2;", "Mensaje.Texto(r);"),
			want: "3.0\n",
		},
		{
			name: "Reals always show decimals (quirk R5, fixed)",
			src:  lines("x Real;", "x = 0.1 + 0.2;", "Mensaje.Texto(x);", "x = 10.0;", "Mensaje.Texto(x);"),
			want: "0.30000000000000004\n10.0\n",
		},
		{
			name:  "captures of every type",
			src:   lines("e Entero;", "r Real;", "t Texto;", "l Logico;", "e = Captura.Entero();", "r = Captura.Real();", "t = Captura.Texto();", "l = Captura.Logico();", `Mensaje.Texto(e, "|", r, "|", t, "|", l);`),
			input: "5\n3.75\nhola costa\nverdadero\n",
			want:  "> > > > 5|3.75|hola costa|verdadero\n",
		},
		{
			name:  "captures accept Windows line endings",
			src:   lines("t Texto;", "t = Captura.Texto();", `Mensaje.Texto("[", t, "]");`),
			input: "hola\r\n",
			want:  "> [hola]\n",
		},
		{
			name:  "invalid captured numbers are asked again (quirk R7, fixed)",
			src:   lines("x Entero;", "r Real;", "l Logico;", "x = Captura.Entero();", "r = Captura.Real();", "l = Captura.Logico();", `Mensaje.Texto(x, " ", r, " ", l);`),
			input: "abc\n12abc\n7\n2,5\n2.5\nsi\n",
			want:  "> Debes escribir un Entero\n> Debes escribir un Entero\n> > Debes escribir un Real\n> > 7 2.5 falso\n",
		},
		{
			name:  "an empty line is a valid Texto",
			src:   lines("t Texto;", "t = Captura.Texto();", `Mensaje.Texto("[", t, "]");`),
			input: "\n",
			want:  "> []\n",
		},
		{
			name: "messages and prompts keep their order",
			src: lines(
				"n Texto;", `Mensaje.Texto("¿Nombre?");`, "n = Captura.Texto();", `Mensaje.Texto("Hola ", n);`,
			),
			input: "Ana\n",
			want:  "¿Nombre?\n> Hola Ana\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := run(t, tt.src, tt.input); got != tt.want {
				t.Errorf("output:\n got: %q\nwant: %q", got, tt.want)
			}
		})
	}
}

func TestRuntimeErrors(t *testing.T) {
	tests := []struct {
		name    string
		src     string
		input   string
		wantOut string
		wantErr string
	}{
		{
			name:    "Entero division by zero (quirk R5, fixed)",
			src:     lines("x Entero;", "x = 0;", `Mensaje.Texto("antes");`, "x = 10 / x;", `Mensaje.Texto("después");`),
			wantOut: "antes\n",
			wantErr: "Error en línea 4, columna 8: División por cero",
		},
		{
			name:    "Real division by zero",
			src:     lines("r Real;", "r = (1.5 + 2) / 0.0;"),
			wantErr: "Error en línea 2, columna 15: División por cero",
		},
		{
			name:    "the input ends before a capture",
			src:     lines("e Entero;", "e = Captura.Entero();"),
			input:   "abc\n",
			wantOut: "> Debes escribir un Entero\n> ",
			wantErr: "Error en línea 2, columna 1: No hay más datos para capturar",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			prog, diags := compiler.Compile(tt.src)
			if len(diags) > 0 {
				t.Fatalf("compile errors: %v", diags)
			}
			var out strings.Builder
			err := New(strings.NewReader(tt.input), &out).Run(prog)

			var runtimeErr *RuntimeError
			if !errors.As(err, &runtimeErr) {
				t.Fatalf("Run error = %v, want a *RuntimeError", err)
			}
			if runtimeErr.Error() != tt.wantErr {
				t.Errorf("error = %q, want %q", runtimeErr.Error(), tt.wantErr)
			}
			if out.String() != tt.wantOut {
				t.Errorf("output before the error = %q, want %q", out.String(), tt.wantOut)
			}
		})
	}
}

// promptWatcher fails the test if a capture reads input before the prompt
// has been written, which would leave an interactive user without a prompt.
type promptWatcher struct {
	t   *testing.T
	out *strings.Builder
}

func (r promptWatcher) Read(p []byte) (int, error) {
	if !strings.HasSuffix(r.out.String(), Prompt) {
		r.t.Errorf("input read before the prompt was shown; output so far: %q", r.out.String())
	}
	return copy(p, "7\n"), nil
}

func TestCapturePromptIsShownBeforeReading(t *testing.T) {
	prog, _ := compiler.Compile(lines(`Mensaje.Texto("Edad:");`, "e Entero;", "e = Captura.Entero();"))
	var out strings.Builder
	if err := New(promptWatcher{t, &out}, &out).Run(prog); err != nil {
		t.Fatal(err)
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("disk full") }

func TestRunReportsWriteErrors(t *testing.T) {
	prog, _ := compiler.Compile(`Mensaje.Texto("hola");`)
	if err := New(strings.NewReader(""), failingWriter{}).Run(prog); err == nil {
		t.Error("Run should return the error of the output writer")
	}
}

func TestFormat(t *testing.T) {
	tests := []struct {
		in   Value
		want string
	}{
		{true, "verdadero"},
		{false, "falso"},
		{int64(7), "7"},
		{float64(7), "7.0"},
		{"texto", "texto"},
	}
	for _, tt := range tests {
		if got := Format(tt.in); got != tt.want {
			t.Errorf("Format(%#v) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
