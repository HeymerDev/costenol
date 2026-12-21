// Package interpreter runs a compiled Costeñol program.
package interpreter

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/HeymerDev/costenol/v2/internal/ast"
	"github.com/HeymerDev/costenol/v2/internal/compiler"
	"github.com/HeymerDev/costenol/v2/internal/diag"
	"github.com/HeymerDev/costenol/v2/internal/token"
)

// Value is a runtime value: int64 (Entero), float64 (Real), string (Texto)
// or bool (Logico). The checker guarantees every variable has a value before
// it is used.
type Value any

// Prompt is printed before reading a value for Captura.
const Prompt = "> "

// RuntimeError is an error that stops a running program, such as a
// division by zero. Its text has the same format as a compile error.
type RuntimeError struct {
	Pos token.Pos
	Msg string
}

func (e *RuntimeError) Error() string { return diag.Errorf(e.Pos, "%s", e.Msg).String() }

// Interpreter holds the variables and the program's input and output.
type Interpreter struct {
	vars  map[string]Value
	types map[string]ast.Type
	in    *bufio.Reader
	out   *bufio.Writer
}

// New returns an interpreter that reads captures from in and prints to out.
func New(in io.Reader, out io.Writer) *Interpreter {
	return &Interpreter{
		vars:  map[string]Value{},
		types: map[string]ast.Type{},
		in:    bufio.NewReader(in),
		out:   bufio.NewWriter(out),
	}
}

// Run executes the statements in order. It returns a *RuntimeError when the
// program stops with an error, or the error of the output writer. What was
// printed before the error is always written.
func (it *Interpreter) Run(prog *compiler.Program) error {
	for _, stmt := range prog.Stmts {
		if err := it.exec(stmt); err != nil {
			if flushErr := it.out.Flush(); flushErr != nil {
				return flushErr
			}
			return err
		}
	}
	return it.out.Flush()
}

func (it *Interpreter) exec(stmt ast.Stmt) error {
	switch s := stmt.(type) {
	case *ast.Declaration:
		it.types[s.Name] = s.Type

	case *ast.Capture:
		v, err := it.capture(s)
		if err != nil {
			return err
		}
		it.vars[s.Name] = v

	case *ast.Print:
		var b strings.Builder
		for _, arg := range s.Args {
			if arg.IsVar {
				b.WriteString(Format(it.vars[arg.Value]))
			} else {
				b.WriteString(arg.Value)
			}
		}
		b.WriteByte('\n')
		if _, err := it.out.WriteString(b.String()); err != nil {
			return err
		}

	case *ast.Assignment:
		v, err := it.eval(s.Value)
		if err != nil {
			return err
		}
		// An operation with only Enteros stored in a Real becomes a Real.
		if n, ok := v.(int64); ok && it.types[s.Name] == ast.TypeReal {
			v = float64(n)
		}
		it.vars[s.Name] = v
	}
	return nil
}

// capture asks for a value until the user writes a valid one for the type
// (quirk R7 in the spec, fixed: invalid numbers used to become NaN).
func (it *Interpreter) capture(s *ast.Capture) (Value, error) {
	for {
		it.out.WriteString(Prompt)
		// Show the prompt before waiting for the user.
		if err := it.out.Flush(); err != nil {
			return nil, err
		}
		line, ok := it.readLine()
		if !ok {
			return nil, &RuntimeError{Pos: s.NamePos, Msg: "No hay más datos para capturar"}
		}
		if v, valid := parseInput(line, s.Type); valid {
			return v, nil
		}
		fmt.Fprintf(it.out, "Debes escribir un %s\n", inputName(s.Type))
	}
}

// readLine returns the next input line without its line ending. ok is false
// when the input has ended.
func (it *Interpreter) readLine() (line string, ok bool) {
	line, err := it.in.ReadString('\n')
	if err != nil && (!errors.Is(err, io.EOF) || line == "") {
		return "", false
	}
	line = strings.TrimSuffix(line, "\n")
	return strings.TrimSuffix(line, "\r"), true
}

func (it *Interpreter) eval(e ast.Expr) (Value, error) {
	switch n := e.(type) {
	case *ast.TextLit:
		return n.Value, nil
	case *ast.BoolLit:
		return n.Value, nil
	case *ast.Ident:
		return it.vars[n.Name], nil
	}
	return it.number(e)
}

// number evaluates an arithmetic expression. The checker guarantees that it
// only contains Enteros and Reals. An operation between two Enteros gives an
// Entero, division included (quirk R1 in the spec, fixed); any Real makes
// the result a Real.
func (it *Interpreter) number(e ast.Expr) (Value, error) {
	switch n := e.(type) {
	case *ast.IntLit:
		return n.Value, nil
	case *ast.RealLit:
		return n.Value, nil
	case *ast.Ident:
		return it.vars[n.Name], nil
	case *ast.Paren:
		return it.number(n.X)
	case *ast.Unary:
		x, err := it.number(n.X)
		if err != nil {
			return nil, err
		}
		if i, ok := x.(int64); ok {
			return -i, nil
		}
		return -toFloat(x), nil
	case *ast.Binary:
		x, err := it.number(n.X)
		if err != nil {
			return nil, err
		}
		y, err := it.number(n.Y)
		if err != nil {
			return nil, err
		}
		return arithmetic(n, x, y)
	}
	return nil, fmt.Errorf("interpreter: unexpected expression %T", e)
}

func arithmetic(n *ast.Binary, x, y Value) (Value, error) {
	xi, xInt := x.(int64)
	yi, yInt := y.(int64)
	if xInt && yInt {
		switch n.Op {
		case token.Plus:
			return xi + yi, nil
		case token.Minus:
			return xi - yi, nil
		case token.Star:
			return xi * yi, nil
		case token.Slash:
			if yi == 0 {
				return nil, divisionByZero(n)
			}
			return xi / yi, nil // truncates toward zero: 5 / 2 is 2
		}
	}

	xf, yf := toFloat(x), toFloat(y)
	switch n.Op {
	case token.Plus:
		return xf + yf, nil
	case token.Minus:
		return xf - yf, nil
	case token.Star:
		return xf * yf, nil
	case token.Slash:
		if yf == 0 {
			return nil, divisionByZero(n)
		}
		return xf / yf, nil
	}
	return nil, fmt.Errorf("interpreter: unexpected operator %s", n.Op)
}

// divisionByZero stops the program (quirk R5 in the spec, fixed: it used to
// give Infinity or NaN).
func divisionByZero(n *ast.Binary) error {
	return &RuntimeError{Pos: n.OpPos, Msg: "División por cero"}
}

func toFloat(v Value) float64 {
	switch v := v.(type) {
	case int64:
		return float64(v)
	case float64:
		return v
	}
	return 0
}

// Format returns the text Mensaje.Texto prints for a value.
func Format(v Value) string {
	switch v := v.(type) {
	case bool:
		if v {
			return "verdadero"
		}
		return "falso"
	case int64:
		return formatInt(v)
	case float64:
		return formatReal(v)
	case string:
		return v
	}
	return ""
}
