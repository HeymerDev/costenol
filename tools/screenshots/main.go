// Command screenshots regenerates the terminal images of the README by
// running real Costeñol programs through the compiler and interpreter:
//
//   - docs/assets/demo.svg: examples/saludo.pqek and its run
//   - docs/assets/errores.svg: tools/screenshots/errores.pqek and its errors
//
// Run it from the repository root after changing those programs, the
// language or its messages:
//
//	go run ./tools/screenshots
//
// docs/assets/banner.svg is drawn by hand and is not generated.
package main

import (
	"fmt"
	"html"
	"os"
	"path/filepath"
	"strings"

	"github.com/HeymerDev/costenol/v2/internal/compiler"
	"github.com/HeymerDev/costenol/v2/internal/interpreter"
	"github.com/HeymerDev/costenol/v2/internal/lexer"
	"github.com/HeymerDev/costenol/v2/internal/token"
)

func main() {
	files, err := generate(".")
	if err != nil {
		fmt.Fprintln(os.Stderr, "screenshots:", err)
		os.Exit(1)
	}
	for path, content := range files {
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "screenshots:", err)
			os.Exit(1)
		}
		fmt.Println("wrote", path)
	}
}

// generate returns the content of every generated image, keyed by its path.
// root is the repository root.
func generate(root string) (map[string]string, error) {
	demo, err := demoSVG(root)
	if err != nil {
		return nil, err
	}
	errs, err := errorsSVG(root)
	if err != nil {
		return nil, err
	}
	assets := filepath.Join(root, "docs", "assets")
	return map[string]string{
		filepath.Join(assets, "demo.svg"):    demo,
		filepath.Join(assets, "errores.svg"): errs,
	}, nil
}

// ---------------------------------------------------------------------------
// Running programs

func readLines(path string) ([]string, error) {
	src, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	text := strings.TrimRight(strings.ReplaceAll(string(src), "\r\n", "\n"), "\n")
	return strings.Split(text, "\n"), nil
}

// session runs a program with the given answers and returns what a user
// would see in an interactive terminal: each answer appears after its prompt.
func session(src string, answers []string) ([]string, error) {
	prog, diags := compiler.Compile(src)
	if len(diags) > 0 {
		return nil, fmt.Errorf("program has errors: %v", diags)
	}
	var out strings.Builder
	input := strings.NewReader(strings.Join(answers, "\n") + "\n")
	if err := interpreter.New(input, &out).Run(prog); err != nil {
		return nil, err
	}

	var lines []string
	for _, line := range strings.Split(strings.TrimRight(out.String(), "\n"), "\n") {
		// Without echo, the prompt and the next output share a line.
		for len(answers) > 0 && strings.HasPrefix(line, interpreter.Prompt) {
			lines = append(lines, interpreter.Prompt+answers[0])
			answers = answers[1:]
			line = strings.TrimPrefix(line, interpreter.Prompt)
		}
		lines = append(lines, line)
	}
	return lines, nil
}

// diagnostics compiles a program that is expected to fail and returns the
// printed errors.
func diagnostics(src string) ([]string, error) {
	_, diags := compiler.Compile(src)
	if len(diags) == 0 {
		return nil, fmt.Errorf("program was expected to have errors")
	}
	lines := make([]string, len(diags))
	for i, d := range diags {
		lines[i] = d.String()
	}
	return lines, nil
}

// ---------------------------------------------------------------------------
// Drawing

const (
	monoFont = `ui-monospace, 'Cascadia Code', 'SF Mono', Menlo, Consolas, 'Liberation Mono', monospace`
	sansFont = `'Segoe UI', -apple-system, 'Helvetica Neue', Arial, sans-serif`
)

// Colors follow the web IDE of the first version of Costeñol.
const (
	colorBackground = "#1e1e2e"
	colorPanel      = "#181825"
	colorChrome     = "#11111b"
	colorBorder     = "#313244"
	colorText       = "#cdd6f4"
	colorDim        = "#6c7086"
	colorPunct      = "#9399b2"
	colorVariable   = "#d0b4ff"
	colorType       = "#a277ff"
	colorString     = "#a6e3a1"
	colorNumber     = "#f9e2af"
	colorBool       = "#f2a07b"
	colorKeyword    = "#89b4fa"
	colorError      = "#f38ba8"
	colorPrompt     = "#94e2d5"
)

func esc(s string) string { return html.EscapeString(s) }

func span(color, text string) string {
	return fmt.Sprintf(`<tspan fill="%s">%s</tspan>`, color, esc(text))
}

// highlight colors one line of Costeñol with the real lexer, keeping the
// original spacing. Lines the lexer rejects are drawn without colors.
func highlight(line string, lineNo int) string {
	toks, err := lexer.Tokenize(lineNo, line)
	if err != nil {
		return span(colorText, line)
	}
	var b strings.Builder
	col := 1
	for i, t := range toks {
		b.WriteString(strings.Repeat(" ", t.Pos.Column-col))
		text := t.Lit
		if t.Kind == token.Text {
			text = `"` + t.Lit + `"`
		}
		b.WriteString(span(tokenColor(toks, i), text))
		col = t.Pos.Column + len([]rune(text))
	}
	return b.String()
}

func tokenColor(toks []token.Token, i int) string {
	t := toks[i]
	switch t.Kind {
	case token.Int, token.Real:
		return colorNumber
	case token.Text:
		return colorString
	case token.Ident:
	default:
		return colorPunct
	}
	switch t.Lit {
	case "Mensaje", "Captura", "Si", "Sino", "Y", "O", "No":
		return colorKeyword
	case "verdadero", "falso":
		return colorBool
	case "Entero", "Real", "Texto", "Logico":
		// In Mensaje.Texto(...) and Captura.Entero() the word is a function.
		if i+1 < len(toks) && toks[i+1].Kind == token.LParen {
			return colorKeyword
		}
		return colorType
	}
	return colorVariable
}

func terminalLine(line string) string {
	switch {
	case strings.HasPrefix(line, "$ "):
		return span(colorPrompt, "$") + " " + span(colorText, line[2:])
	case strings.HasPrefix(line, interpreter.Prompt):
		return span(colorPrompt, ">") + " " + span(colorNumber, strings.TrimPrefix(line, interpreter.Prompt))
	case strings.HasPrefix(line, "Error"):
		return span(colorError, line)
	}
	return span(colorText, line)
}

// window draws the frame of a dark window with its title bar.
func window(b *strings.Builder, w, h int, title string) {
	fmt.Fprintf(b, `  <rect x="0.5" y="0.5" width="%d" height="%d" rx="12" fill="%s" stroke="%s"/>`+"\n", w-1, h-1, colorBackground, colorBorder)
	fmt.Fprintf(b, `  <path d="M12.5 0.5 H%.1f A12 12 0 0 1 %.1f 12.5 V40 H0.5 V12.5 A12 12 0 0 1 12.5 0.5 Z" fill="%s"/>`+"\n", float64(w)-12.5, float64(w)-0.5, colorChrome)
	b.WriteString(`  <circle cx="24" cy="20" r="6" fill="#f38ba8"/><circle cx="44" cy="20" r="6" fill="#f9e2af"/><circle cx="64" cy="20" r="6" fill="#a6e3a1"/>` + "\n")
	fmt.Fprintf(b, `  <text x="%d" y="25" text-anchor="middle" font-family="%s" font-size="13" fill="%s">%s</text>`+"\n", w/2, sansFont, colorDim, esc(title))
}

func label(b *strings.Builder, x, y int, text string) {
	fmt.Fprintf(b, `  <text x="%d" y="%d" font-family="%s" font-size="12" fill="%s" letter-spacing="1">%s</text>`+"\n", x, y, sansFont, colorDim, esc(text))
}

// code draws numbered, highlighted lines. Lines listed in marked get a red
// bar in the gutter.
func code(b *strings.Builder, x, y, lineHeight, fontSize int, lines []string, marked map[int]bool) {
	for i, line := range lines {
		ly := y + i*lineHeight
		if marked[i+1] {
			fmt.Fprintf(b, `  <rect x="%d" y="%d" width="3" height="%d" rx="1.5" fill="%s"/>`+"\n", x-4, ly-fontSize, lineHeight-4, colorError)
		}
		fmt.Fprintf(b, `  <text x="%d" y="%d" text-anchor="end" fill="%s">%d</text>`, x+28, ly, colorDim, i+1)
		fmt.Fprintf(b, `<text x="%d" y="%d">%s</text>`+"\n", x+44, ly, highlight(line, i+1))
	}
}

func terminal(b *strings.Builder, x, y, lineHeight int, lines []string) {
	for i, line := range lines {
		fmt.Fprintf(b, `  <text x="%d" y="%d">%s</text>`+"\n", x, y+i*lineHeight, terminalLine(line))
	}
}

func svg(w, h int, alt, body string) string {
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" role="img" aria-label="%s">
  <style>text { white-space: pre; }</style>
%s</svg>
`, w, h, w, h, esc(alt), body)
}

// demoSVG draws examples/saludo.pqek next to a terminal running it.
func demoSVG(root string) (string, error) {
	src, err := readLines(filepath.Join(root, "examples", "saludo.pqek"))
	if err != nil {
		return "", err
	}
	run, err := session(strings.Join(src, "\n"), []string{"Heymer", "24"})
	if err != nil {
		return "", err
	}
	term := append([]string{"$ costenol saludo.pqek"}, run...)

	const (
		w, split   = 1080, 600
		lineHeight = 24
		fontSize   = 15
		top        = 84
	)
	h := top + len(src)*lineHeight - 6 + 22

	var b strings.Builder
	window(&b, w, h, "Costeñol")
	fmt.Fprintf(&b, `  <path d="M0.5 40 V%.1f A12 12 0 0 0 12.5 %.1f H%d V40 Z" fill="%s"/>`+"\n", float64(h)-12.5, float64(h)-0.5, split, colorPanel)
	fmt.Fprintf(&b, `  <line x1="%d" y1="40" x2="%d" y2="%d" stroke="%s"/>`+"\n", split, split, h, colorBorder)
	label(&b, 20, 60, "SALUDO.PQEK")
	label(&b, split+24, 60, "TERMINAL")
	fmt.Fprintf(&b, `  <g font-family="%s" font-size="%d">`+"\n", monoFont, fontSize)
	code(&b, 4, top, lineHeight, fontSize, src, nil)
	terminal(&b, split+24, top, lineHeight, term)
	// Blinking-cursor block after the last line.
	fmt.Fprintf(&b, `  <rect x="%d" y="%d" width="9" height="%d" fill="%s" opacity="0.7"/>`+"\n", split+24, top+len(term)*lineHeight-fontSize+2, fontSize+2, colorText)
	b.WriteString("  </g>\n")

	return svg(w, h, "Un programa de Costeñol y su ejecución en la terminal", b.String()), nil
}

// errorsSVG draws tools/screenshots/errores.pqek above the errors it gets.
func errorsSVG(root string) (string, error) {
	src, err := readLines(filepath.Join(root, "tools", "screenshots", "errores.pqek"))
	if err != nil {
		return "", err
	}
	errs, err := diagnostics(strings.Join(src, "\n"))
	if err != nil {
		return "", err
	}
	term := append([]string{"$ costenol errores.pqek"}, errs...)

	marked := map[int]bool{}
	for _, line := range errs {
		var n int
		if _, err := fmt.Sscanf(lastField(line), "%d", &n); err == nil {
			marked[n] = true
		}
	}

	const (
		w          = 820
		lineHeight = 23
		fontSize   = 14
		codeTop    = 82
	)
	sep := codeTop - 4 + len(src)*lineHeight + 6
	termTop := sep + 44
	h := termTop + len(term)*lineHeight - 4 + 14

	var b strings.Builder
	window(&b, w, h, "Costeñol")
	label(&b, 20, 60, "ERRORES.PQEK")
	fmt.Fprintf(&b, `  <path d="M0.5 %d H%.1f V%.1f A12 12 0 0 1 %.1f %.1f H12.5 A12 12 0 0 1 0.5 %.1f Z" fill="%s"/>`+"\n",
		sep, float64(w)-0.5, float64(h)-12.5, float64(w)-12.5, float64(h)-0.5, float64(h)-12.5, colorPanel)
	fmt.Fprintf(&b, `  <line x1="0" y1="%d" x2="%d" y2="%d" stroke="%s"/>`+"\n", sep, w, sep, colorBorder)
	label(&b, 20, sep+22, "TERMINAL")
	fmt.Fprintf(&b, `  <g font-family="%s" font-size="%d">`+"\n", monoFont, fontSize)
	code(&b, 8, codeTop, lineHeight, fontSize, src, marked)
	terminal(&b, 24, termTop, lineHeight, term)
	b.WriteString("  </g>\n")

	return svg(w, h, "Errores de compilación de Costeñol con su número de línea", b.String()), nil
}

// lastField returns the line number in "Error en línea N: ..." or
// "Error sintáctico en línea N".
func lastField(msg string) string {
	_, after, _ := strings.Cut(msg, "línea ")
	return after
}
