package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "rewrite the .expected files with the current output")

const casesDir = "testdata/cases"

// TestGolden runs every testdata/cases/NAME.pqek program with NAME.input as
// standard input (if present) and compares standard output and exit code
// with NAME.expected. Run `go test . -update` to regenerate the
// expected files after an intended change.
func TestGolden(t *testing.T) {
	programs, err := filepath.Glob(filepath.Join(casesDir, "*.pqek"))
	if err != nil {
		t.Fatal(err)
	}
	if len(programs) == 0 {
		t.Fatalf("no cases found in %s", casesDir)
	}

	for _, program := range programs {
		base := strings.TrimSuffix(program, ".pqek")
		t.Run(filepath.Base(base), func(t *testing.T) {
			input, err := os.ReadFile(base + ".input")
			if err != nil && !os.IsNotExist(err) {
				t.Fatal(err)
			}

			var stdout, stderr bytes.Buffer
			code := run([]string{program}, bytes.NewReader(input), &stdout, &stderr)
			got := fmt.Sprintf("%s--- exit code: %d\n", stdout.String(), code)

			if *update {
				if err := os.WriteFile(base+".expected", []byte(got), 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}

			want, err := os.ReadFile(base + ".expected")
			if err != nil {
				t.Fatalf("missing expected output (run with -update to create it): %v", err)
			}
			if w := strings.ReplaceAll(string(want), "\r\n", "\n"); got != w {
				t.Errorf("output differs\n--- want ---\n%s--- got ---\n%s", w, got)
			}
		})
	}
}

// TestExamplesCompile keeps the programs in examples/ free of compile
// errors. Their output depends on what the user types, so it is not checked.
func TestExamplesCompile(t *testing.T) {
	examples, err := filepath.Glob(filepath.Join("examples", "*.pqek"))
	if err != nil {
		t.Fatal(err)
	}
	if len(examples) == 0 {
		t.Fatal("no examples found")
	}
	for _, example := range examples {
		t.Run(filepath.Base(example), func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			input := strings.NewReader(strings.Repeat("1\n", 10))
			if code := run([]string{example}, input, &stdout, &stderr); code != 0 {
				t.Errorf("exit code %d\nstdout:\n%s\nstderr:\n%s", code, stdout.String(), stderr.String())
			}
		})
	}
}

func TestRunArguments(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		wantCode int
		wantOut  string
	}{
		{"no arguments", nil, 1, "Debes enviar un archivo .pqek\n"},
		{"long help flag", []string{"--help"}, 0, usage},
		{"short help flag", []string{"-h"}, 0, usage},
		{"long version flag", []string{"--version"}, 0, "costenol dev\n"},
		{"short version flag", []string{"-v"}, 0, "costenol dev\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run(tt.args, strings.NewReader(""), &stdout, &stderr)
			if code != tt.wantCode || stdout.String() != tt.wantOut {
				t.Errorf("run(%q) = %d, %q; want %d, %q", tt.args, code, stdout.String(), tt.wantCode, tt.wantOut)
			}
		})
	}
}

func TestCheckDoesNotRunTheProgram(t *testing.T) {
	const valid = "x Entero;\nx = Captura.Entero();\nMensaje.Texto(x);\n"
	const invalid = "x Entero;\n  x = \"a\";\ny = 1;\n"
	file := filepath.Join(t.TempDir(), "programa.pqek")
	if err := os.WriteFile(file, []byte(invalid), 0o644); err != nil {
		t.Fatal(err)
	}
	const errorsOfInvalid = "Error en línea 2, columna 7: Tipos incompatibles\n" +
		"Error en línea 3, columna 1: Variable 'y' no definida\n"

	tests := []struct {
		name     string
		args     []string
		stdin    string
		wantCode int
		wantOut  string
	}{
		{"valid program from standard input", []string{"--check", "-"}, valid, 0, ""},
		{"errors from standard input", []string{"--check", "-"}, invalid, 1, errorsOfInvalid},
		{"errors from a file", []string{"--check", file}, "", 1, errorsOfInvalid},
		{"without a file", []string{"--check"}, "", 1, "Debes enviar un archivo .pqek\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run(tt.args, strings.NewReader(tt.stdin), &stdout, &stderr)
			if code != tt.wantCode || stdout.String() != tt.wantOut || stderr.Len() != 0 {
				t.Errorf("run(%q) = %d, %q, stderr %q; want %d, %q", tt.args, code, stdout.String(), stderr.String(), tt.wantCode, tt.wantOut)
			}
		})
	}
}

func TestModuleVersion(t *testing.T) {
	tests := map[string]string{
		"v2.0.1":   "v2.0.1",
		"(devel)":  "dev",
		"":         "dev",
		"v2.1.0-0": "v2.1.0-0",
	}
	for in, want := range tests {
		if got := moduleVersion(in); got != want {
			t.Errorf("moduleVersion(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestVersionSetAtBuildTimeWins(t *testing.T) {
	old := version
	t.Cleanup(func() { version = old })
	version = "v2.0.1"

	if got := currentVersion(); got != "v2.0.1" {
		t.Errorf("currentVersion() = %q, want %q", got, "v2.0.1")
	}
}

func TestRunMissingFile(t *testing.T) {
	var stdout, stderr bytes.Buffer
	missing := filepath.Join(t.TempDir(), "no-existe.pqek")

	code := run([]string{missing}, strings.NewReader(""), &stdout, &stderr)

	if code != 1 {
		t.Errorf("exit code = %d, want 1", code)
	}
	if stdout.Len() != 0 {
		t.Errorf("stdout = %q, want nothing", stdout.String())
	}
	if !strings.HasPrefix(stderr.String(), "No se pudo leer el archivo '") {
		t.Errorf("stderr = %q, want a read error", stderr.String())
	}
}
