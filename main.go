// Command costenol compiles and runs a Costeñol program.
//
//	costenol archivo.pqek
//	costenol --check archivo.pqek
//	costenol --version
//	costenol --help
package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime/debug"

	"github.com/HeymerDev/costenol/v2/internal/compiler"
	"github.com/HeymerDev/costenol/v2/internal/interpreter"
)

// version is set at build time by the release workflow:
//
//	go build -ldflags "-X main.version=v2.0.1" .
//
// When it is not set, currentVersion reads the module version that
// `go install github.com/HeymerDev/costenol/v2@v2.0.1` records in the binary.
var version = "dev"

// currentVersion returns the version printed by --version.
func currentVersion() string {
	if version != "dev" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok {
		return moduleVersion(info.Main.Version)
	}
	return version
}

// moduleVersion turns the version Go records for the main module into the
// one shown to users. Local builds record "(devel)" or nothing.
func moduleVersion(v string) string {
	if v == "" || v == "(devel)" {
		return "dev"
	}
	return v
}

// The messages below are printed to the user, so they are in Spanish.
const (
	usage = `Uso: costenol <archivo.pqek>

Compila y ejecuta un programa de Costeñol.

Opciones:
  --check          revisa el programa y muestra sus errores, sin ejecutarlo
                   (con - en lugar del archivo, lo lee de la entrada estándar)
  -h, --help       muestra esta ayuda
  -v, --version    muestra la versión
`
	missingFile = "Debes enviar un archivo .pqek"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

// run executes the command and returns its exit code: 0 on success, 1 when
// the file cannot be read, the program has compile or runtime errors, or
// the output fails.
func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stdout, missingFile)
		return 1
	}

	switch args[0] {
	case "-h", "--help":
		fmt.Fprint(stdout, usage)
		return 0
	case "-v", "--version":
		fmt.Fprintf(stdout, "costenol %s\n", currentVersion())
		return 0
	}

	// --check only compiles. Editors use it with "-" to check unsaved text.
	checkOnly := args[0] == "--check"
	if checkOnly {
		args = args[1:]
		if len(args) == 0 {
			fmt.Fprintln(stdout, missingFile)
			return 1
		}
	}

	src, err := readSource(args[0], checkOnly, stdin)
	if err != nil {
		fmt.Fprintf(stderr, "No se pudo leer el archivo '%s': %v\n", args[0], err)
		return 1
	}

	prog, diags := compiler.Compile(string(src))
	if len(diags) > 0 {
		w := bufio.NewWriter(stdout)
		for _, d := range diags {
			fmt.Fprintln(w, d)
		}
		if err := w.Flush(); err != nil {
			fmt.Fprintf(stderr, "Error al escribir la salida: %v\n", err)
		}
		return 1
	}

	if checkOnly {
		return 0
	}

	if err := interpreter.New(stdin, stdout).Run(prog); err != nil {
		// A runtime error, like a division by zero, is part of the program
		// output; a failure to write the output is not.
		var runtimeErr *interpreter.RuntimeError
		if errors.As(err, &runtimeErr) {
			fmt.Fprintln(stdout, runtimeErr)
		} else {
			fmt.Fprintf(stderr, "Error al escribir la salida: %v\n", err)
		}
		return 1
	}
	return 0
}

// readSource reads the program. "-" means standard input, but only with
// --check: a running program needs standard input for Captura.
func readSource(path string, checkOnly bool, stdin io.Reader) ([]byte, error) {
	if checkOnly && path == "-" {
		return io.ReadAll(stdin)
	}
	return os.ReadFile(path)
}
