package compiler

import (
	"regexp"
	"strings"

	"github.com/HeymerDev/costenol/v2/internal/ast"
	"github.com/HeymerDev/costenol/v2/internal/diag"
	"github.com/HeymerDev/costenol/v2/internal/token"
)

// block is a Si that has not been closed yet.
type block struct {
	current *ast.If // the last Si of a chain of Sino Si
	inElse  bool    // lines go to current.Else
	brace   token.Pos
	broken  bool // its first line has an error, already reported
}

// builder joins the lines of a program into nested statements.
type builder struct {
	stmts []ast.Stmt
	open  []*block
	// closed is the block closed by the previous line, which a Sino on its
	// own line can continue.
	closed *block
	diags  []diag.Diagnostic
}

func (b *builder) errorf(pos token.Pos, format string, args ...any) {
	b.diags = append(b.diags, diag.Errorf(pos, format, args...))
}

func (b *builder) top() *block {
	if len(b.open) == 0 {
		return nil
	}
	return b.open[len(b.open)-1]
}

func (b *builder) append(s ast.Stmt) {
	switch top := b.top(); {
	case top == nil:
		b.stmts = append(b.stmts, s)
	case top.inElse:
		top.current.Else = append(top.current.Else, s)
	default:
		top.current.Then = append(top.current.Then, s)
	}
}

func (b *builder) openBlock(cond ast.Expr, brace token.Pos, broken bool) {
	s := &ast.If{Cond: cond}
	b.append(s)
	b.open = append(b.open, &block{current: s, brace: brace, broken: broken})
}

func (b *builder) closeBlock() *block {
	top := b.top()
	if top != nil {
		b.open = b.open[:len(b.open)-1]
	}
	return top
}

// add places a correct line in the tree.
func (b *builder) add(line ast.Stmt) {
	previous := b.closed
	b.closed = nil

	switch line := line.(type) {
	case *ast.IfHeader:
		b.openBlock(line.Cond, line.Brace, false)
	case *ast.ElseHeader:
		if line.Closes {
			previous = b.closeBlock()
		}
		if previous == nil || previous.inElse {
			if previous != nil && !previous.broken {
				b.errorf(line.Pos, "Este Si ya tiene un Sino")
			} else {
				b.errorf(line.Pos, "Sino sin un Si antes")
			}
			b.openBlock(nil, line.Brace, true)
			return
		}
		b.openElse(previous, line)
	case *ast.BlockEnd:
		if b.closed = b.closeBlock(); b.closed == nil {
			b.errorf(line.Pos, "'}' sin un bloque que cerrar")
		}
	default:
		b.append(line)
	}
}

// openElse continues a Si with its Sino or Sino Si.
func (b *builder) openElse(si *block, line *ast.ElseHeader) {
	si.brace = line.Brace
	if line.Cond == nil {
		si.inElse = true
	} else {
		next := &ast.If{Cond: line.Cond}
		si.current.Else = []ast.Stmt{next}
		si.current = next
	}
	b.open = append(b.open, si)
}

var (
	// assignmentTarget finds the variable of a line that looks like an
	// assignment, even when the rest of the line has a syntax error.
	assignmentTarget = regexp.MustCompile(`^\s*([A-Za-zñÑ][A-Za-z0-9ñÑ]*)\s*=`)
	// blockWord finds a line that tries to start a block.
	blockWord = regexp.MustCompile(`^(Si|Sino)\b`)
)

// addBroken places a line with a syntax error. It still opens and closes
// blocks when the line looks like it does, so one mistake does not cause
// errors about braces in the rest of the program.
func (b *builder) addBroken(line string) {
	b.closed = nil
	rest, closes := strings.CutPrefix(strings.TrimSpace(line), "}")
	if closes {
		b.closeBlock()
	}
	opened, closed := strings.Count(rest, "{"), strings.Count(rest, "}")
	missing := opened == 0 && !strings.HasSuffix(rest, ";")
	if blockWord.MatchString(strings.TrimSpace(rest)) && (opened > closed || missing) {
		b.openBlock(nil, token.Pos{}, true)
		return
	}
	bad := &ast.Bad{}
	if m := assignmentTarget.FindStringSubmatch(line); m != nil {
		bad.Name = m[1]
	}
	b.append(bad)
}

// finish reports the blocks that were never closed.
func (b *builder) finish() {
	for _, open := range b.open {
		if !open.broken {
			b.errorf(open.brace, "Falta '}' para cerrar este bloque")
		}
	}
}
