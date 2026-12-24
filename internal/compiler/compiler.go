// Package compiler runs the front end of Costeñol: lexer, parser and
// checker, line by line, collecting every diagnostic.
package compiler

import (
	"errors"
	"sort"
	"strings"
	"unicode"

	"github.com/HeymerDev/costenol/v2/internal/ast"
	"github.com/HeymerDev/costenol/v2/internal/checker"
	"github.com/HeymerDev/costenol/v2/internal/diag"
	"github.com/HeymerDev/costenol/v2/internal/lexer"
	"github.com/HeymerDev/costenol/v2/internal/parser"
	"github.com/HeymerDev/costenol/v2/internal/token"
)

// Program is a compiled program ready to run.
type Program struct {
	Stmts []ast.Stmt
}

// byteOrderMark may appear at the start of files saved by some editors.
const byteOrderMark = 0xFEFF

// Compile analyzes the whole source. It does not stop at the first error:
// it returns every diagnostic in line order. The program is only valid when
// there are no diagnostics.
func Compile(src string) (*Program, []diag.Diagnostic) {
	var diags []diag.Diagnostic
	var tree builder

	src = strings.TrimPrefix(src, string(rune(byteOrderMark)))
	for i, line := range strings.Split(src, "\n") {
		lineNo := i + 1
		// This also removes the '\r' of Windows line endings. The indentation
		// stays, because error columns count from the start of the line.
		line = strings.TrimRightFunc(line, unicode.IsSpace)
		if line == "" {
			continue
		}

		stmt, err := parseLine(lineNo, line)
		if err != nil {
			diags = append(diags, syntaxDiagnostic(lineNo, err))
			tree.addBroken(line)
			continue
		}
		tree.add(stmt)
	}
	tree.finish()
	diags = append(diags, tree.diags...)

	table := checker.NewSymbolTable()
	for _, stmt := range tree.stmts {
		diags = append(diags, checker.Check(stmt, table)...)
	}

	sort.SliceStable(diags, func(i, j int) bool { return diags[i].Pos.Line < diags[j].Pos.Line })
	return &Program{Stmts: tree.stmts}, diags
}

func parseLine(lineNo int, line string) (ast.Stmt, error) {
	toks, err := lexer.Tokenize(lineNo, line)
	if err != nil {
		return nil, err
	}
	return parser.ParseLine(toks)
}

func syntaxDiagnostic(lineNo int, err error) diag.Diagnostic {
	var lexErr *lexer.Error
	var parseErr *parser.Error
	switch {
	case errors.As(err, &lexErr):
		return diag.SyntaxError(lexErr.Pos, lexErr.Msg)
	case errors.As(err, &parseErr):
		pos := parseErr.Pos
		pos.Line = lineNo // an empty token list has no line
		return diag.SyntaxError(pos, parseErr.Msg)
	}
	return diag.SyntaxError(token.Pos{Line: lineNo, Column: 1}, err.Error())
}
