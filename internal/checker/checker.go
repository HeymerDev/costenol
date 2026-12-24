// Package checker validates variables and types, statement by statement,
// filling the symbol table as declarations appear.
package checker

import (
	"github.com/HeymerDev/costenol/v2/internal/ast"
	"github.com/HeymerDev/costenol/v2/internal/diag"
	"github.com/HeymerDev/costenol/v2/internal/token"
)

// Check validates one statement, with the blocks inside it, and returns its
// diagnostics. It updates the table, so statements must be checked in source
// order.
func Check(s ast.Stmt, table *SymbolTable) []diag.Diagnostic {
	c := &checker{table: table}
	c.stmt(s)
	return c.diags
}

type checker struct {
	table *SymbolTable
	diags []diag.Diagnostic
}

func (c *checker) errorf(pos token.Pos, format string, args ...any) {
	c.diags = append(c.diags, diag.Errorf(pos, format, args...))
}

// reservedWords cannot be used as variable names (quirk R11 in the spec,
// fixed).
var reservedWords = map[string]bool{
	"verdadero": true, "falso": true,
	"Mensaje": true, "Captura": true,
	"Entero": true, "Real": true, "Texto": true, "Logico": true,
	"Si": true, "Sino": true,
	"Y": true, "O": true, "No": true,
}

// notReserved reports an error when name is a reserved word.
func (c *checker) notReserved(name string, pos token.Pos) bool {
	if reservedWords[name] {
		c.errorf(pos, "'%s' es una palabra reservada", name)
		return false
	}
	return true
}

// declared returns the type of a variable, or reports an error when it
// cannot exist or was not declared.
func (c *checker) declared(name string, pos token.Pos) (ast.Type, bool) {
	if !c.notReserved(name, pos) {
		return "", false
	}
	typ, ok := c.table.Lookup(name)
	if !ok {
		c.errorf(pos, "Variable '%s' no definida", name)
	}
	return typ, ok
}

// withValue reports a variable used before it was assigned or captured
// (quirk R4 in the spec, fixed: it used to print null).
func (c *checker) withValue(name string, pos token.Pos) bool {
	switch c.table.values[name] {
	case noValue:
		c.errorf(pos, "La variable '%s' no tiene valor", name)
	case maybeValue:
		c.errorf(pos, "La variable '%s' puede no tener valor", name)
	case hasValue:
		return true
	}
	return false
}

func (c *checker) stmt(s ast.Stmt) {
	switch s := s.(type) {
	case *ast.Declaration:
		if !c.notReserved(s.Name, s.NamePos) {
			return
		}
		if _, exists := c.table.Lookup(s.Name); exists {
			c.errorf(s.NamePos, "La variable '%s' ya fue declarada", s.Name)
			return
		}
		c.table.declare(s.Name, s.Type)

	case *ast.Capture:
		typ, ok := c.declared(s.Name, s.NamePos)
		if !ok {
			return
		}
		c.table.assign(s.Name)
		if typ != s.Type {
			c.errorf(s.TypePos, "La captura no corresponde al tipo '%s'", typ)
		}

	case *ast.Print:
		// Only the first problem is reported, like the original CLI.
		for _, arg := range s.Args {
			if !arg.IsVar {
				continue
			}
			if _, ok := c.declared(arg.Value, arg.Pos); !ok || !c.withValue(arg.Value, arg.Pos) {
				return
			}
		}

	case *ast.Assignment:
		target, ok := c.declared(s.Name, s.NamePos)
		if !ok {
			return
		}
		c.assignment(s, target)
		// The variable has a value after this line, even if the line has
		// errors, so one mistake does not cause more on the following lines.
		c.table.assign(s.Name)

	case *ast.If:
		c.ifStmt(s)

	case *ast.Bad:
		// The syntax error was already reported. If the line assigns a
		// variable, assume it did, for the same reason.
		c.table.assign(s.Name)
	}
}

func (c *checker) ifStmt(s *ast.If) {
	if s.Cond != nil {
		if typ := c.expr(s.Cond); typ != "" && typ != ast.TypeBool {
			c.errorf(ast.StartPos(s.Cond), "La condición debe ser de tipo Logico, no %s", typ)
		}
	}

	before := c.table
	afterThen := c.block(before, s.Then)
	afterElse := c.block(before, s.Else)
	c.table = before
	c.table.merge(afterThen, afterElse)
	if s.Cond == nil {
		c.table.assumeValues() // do not add errors to a broken Si
	}
}

// block checks the statements of a block starting from the given table and
// returns how the table ends.
func (c *checker) block(from *SymbolTable, stmts []ast.Stmt) *SymbolTable {
	c.table = from.clone()
	for _, s := range stmts {
		c.stmt(s)
	}
	return c.table
}

func (c *checker) assignment(s *ast.Assignment, target ast.Type) {
	errorsBefore := len(c.diags)
	typ := c.expr(s.Value)
	failed := len(c.diags) > errorsBefore

	if isArithmetic(s.Value) && !target.IsNumeric() {
		// A text or a logical value inside the operation is the real problem.
		if !failed || !hasLiteral(s.Value) {
			c.errorf(s.ValuePos, "No se puede asignar operación matemática a '%s'", target)
		}
		return
	}
	// An Entero can be stored in a Real (quirk R10 in the spec, fixed), but
	// not the other way around (quirk R8, fixed).
	if !failed && typ != target && !(typ == ast.TypeInt && target == ast.TypeReal) {
		c.errorf(s.ValuePos, "Tipos incompatibles")
	}
}

// isArithmetic reports whether e is an operation with + - * /.
func isArithmetic(e ast.Expr) bool {
	switch n := ast.Unparen(e).(type) {
	case *ast.Unary:
		return n.Op == token.Minus
	case *ast.Binary:
		return n.Op.IsOperator()
	}
	return false
}

// hasLiteral reports whether e contains a text, verdadero or falso.
func hasLiteral(e ast.Expr) bool {
	found := false
	ast.Walk(e, func(e ast.Expr) {
		switch e.(type) {
		case *ast.TextLit, *ast.BoolLit:
			found = true
		}
	})
	return found
}

// expr checks an expression and returns its type, or "" when an error makes
// it unknown. Errors are reported in source order.
func (c *checker) expr(e ast.Expr) ast.Type {
	switch n := e.(type) {
	case *ast.IntLit:
		return ast.TypeInt
	case *ast.RealLit:
		return ast.TypeReal
	case *ast.TextLit:
		return ast.TypeText
	case *ast.BoolLit:
		return ast.TypeBool
	case *ast.Paren:
		return c.expr(n.X)
	case *ast.Ident:
		typ, ok := c.declared(n.Name, n.Pos)
		if !ok || !c.withValue(n.Name, n.Pos) {
			return ""
		}
		return typ
	case *ast.Unary:
		if n.Op == token.Not {
			c.logical(n.X, n.Op)
			return ast.TypeBool
		}
		return c.number(n.X)
	case *ast.Binary:
		switch {
		case n.Op == token.And || n.Op == token.Or:
			c.logical(n.X, n.Op)
			c.logical(n.Y, n.Op)
			return ast.TypeBool
		case n.Op.IsComparison():
			c.comparison(n)
			return ast.TypeBool
		}
		return arithmeticType(c.number(n.X), c.number(n.Y))
	}
	return ""
}

// arithmeticType is the type of an operation: any Real makes it a Real, and
// an operation with only Enteros gives an Entero, division included (quirk
// R1 in the spec, fixed).
func arithmeticType(x, y ast.Type) ast.Type {
	switch {
	case x == "" || y == "":
		return ""
	case x == ast.TypeReal || y == ast.TypeReal:
		return ast.TypeReal
	}
	return ast.TypeInt
}

// number checks an operand of an arithmetic operation.
func (c *checker) number(e ast.Expr) ast.Type {
	if v, ok := ast.Unparen(e).(*ast.Ident); ok {
		typ, ok := c.declared(v.Name, v.Pos)
		if !ok {
			return ""
		}
		if !typ.IsNumeric() {
			c.errorf(v.Pos, "Variable '%s' incompatible en operación matemática", v.Name)
			return ""
		}
		if !c.withValue(v.Name, v.Pos) {
			return ""
		}
		return typ
	}

	typ := c.expr(e)
	if typ != "" && !typ.IsNumeric() {
		c.errorf(ast.StartPos(e), "No se puede usar %s en operaciones matemáticas", typ)
		return ""
	}
	return typ
}

// logical checks an operand of Y, O or No.
func (c *checker) logical(e ast.Expr, op token.Kind) {
	if typ := c.expr(e); typ != "" && typ != ast.TypeBool {
		c.errorf(ast.StartPos(e), "%s necesita valores de tipo Logico, no %s", op, typ)
	}
}

// comparison accepts two numbers, or two values of the same type with == and
// != only.
func (c *checker) comparison(n *ast.Binary) {
	x, y := c.expr(n.X), c.expr(n.Y)
	switch {
	case x == "" || y == "" || x.IsNumeric() && y.IsNumeric():
	case x != y:
		c.errorf(n.OpPos, "No se puede comparar %s con %s", x, y)
	case n.Op != token.Equal && n.Op != token.NotEqual:
		c.errorf(n.OpPos, "%s no sirve para comparar valores de tipo %s", n.Op, x)
	}
}
