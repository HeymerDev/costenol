// The fuzz test lives in the external package compiler_test because it also
// runs the interpreter, which imports this package.
package compiler_test

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/HeymerDev/costenol/v2/internal/compiler"
	"github.com/HeymerDev/costenol/v2/internal/interpreter"
)

// FuzzCompile feeds random programs to the compiler and, when they compile,
// to the interpreter. It checks that nothing panics and that diagnostics are
// consistent. Run it with:
//
//	go test -fuzz=FuzzCompile -fuzztime=30s ./internal/compiler
//
// Without -fuzz, `go test` only runs the seed corpus below.
func FuzzCompile(f *testing.F) {
	// Every golden program is a seed, with its input when it has one.
	programs, err := filepath.Glob(filepath.Join("..", "..", "testdata", "cases", "*.pqek"))
	if err != nil {
		f.Fatal(err)
	}
	for _, program := range programs {
		src, err := os.ReadFile(program)
		if err != nil {
			f.Fatal(err)
		}
		input, _ := os.ReadFile(strings.TrimSuffix(program, ".pqek") + ".input")
		f.Add(string(src), string(input))
	}

	// Short seeds that are easy to mutate into edge cases.
	for _, src := range []string{
		"",
		";",
		"x",
		"x =",
		`"`,
		"Mensaje.Texto(",
		"x Entero;\nx = ((((1))));",
		"x Real;\nx = -(-(-1.5)) / 0;",
		"ñ Entero;\nMensaje.Texto(ñ);",
	} {
		f.Add(src, "")
	}

	f.Fuzz(func(t *testing.T, src, input string) {
		prog, diags := compiler.Compile(src)

		lineCount := strings.Count(src, "\n") + 1
		lastLine := 0
		for _, d := range diags {
			if d.Pos.Line < 1 || d.Pos.Line > lineCount {
				t.Fatalf("diagnostic %q has line %d, outside 1..%d", d, d.Pos.Line, lineCount)
			}
			if d.Pos.Line < lastLine {
				t.Fatalf("diagnostics are not in line order: line %d after line %d", d.Pos.Line, lastLine)
			}
			lastLine = d.Pos.Line
			if d.String() == "" {
				t.Fatalf("diagnostic at line %d prints nothing", d.Pos.Line)
			}
		}

		// Compiling is deterministic.
		_, again := compiler.Compile(src)
		if !reflect.DeepEqual(diags, again) {
			t.Fatalf("Compile is not deterministic:\n first: %v\nsecond: %v", diags, again)
		}

		if len(diags) > 0 {
			return
		}
		// Division by zero or running out of input are expected runtime
		// errors; anything else (or a panic) is a bug.
		var runtimeErr *interpreter.RuntimeError
		if err := interpreter.New(strings.NewReader(input), io.Discard).Run(prog); err != nil && !errors.As(err, &runtimeErr) {
			t.Fatalf("Run returned error: %v", err)
		}
	})
}
