// Package checker validates variables and types, statement by statement,
// filling the symbol table as declarations appear.
package checker

import (
	"github.com/HeymerDev/costenol/v2/internal/ast"
	"github.com/HeymerDev/costenol/v2/internal/diag"
	"github.com/HeymerDev/costenol/v2/internal/token"
)

// SymbolTable holds the type of every declared variable. There is a single
// global scope.
type SymbolTable struct {
	types map[string]ast.Type
}

// NewSymbolTable returns an empty table.
func NewSymbolTable() *SymbolTable {
	return &SymbolTable{types: map[string]ast.Type{}}
}

// Lookup returns the type of a declared variable.
func (t *SymbolTable) Lookup(name string) (ast.Type, bool) {
	typ, ok := t.types[name]
	return typ, ok
}

// Check validates one statement and returns its diagnostics. A valid
// declaration is added to the table, so statements must be checked in
// source order.
func Check(s ast.Stmt, table *SymbolTable) []diag.Diagnostic {
	switch s := s.(type) {
	case *ast.Declaration:
		if _, exists := table.types[s.Name]; exists {
			return one(diag.Errorf(s.NamePos, "La variable '%s' ya fue declarada", s.Name))
		}
		table.types[s.Name] = s.Type
		return nil

	case *ast.Capture:
		typ, ok := table.Lookup(s.Name)
		if !ok {
			return one(undefined(s.Name, s.NamePos))
		}
		if typ != s.Type {
			return one(diag.Errorf(s.TypePos, "La captura no corresponde al tipo '%s'", typ))
		}
		return nil

	case *ast.Print:
		// Only the first undefined variable is reported, like the original CLI.
		for _, arg := range s.Args {
			if _, ok := table.Lookup(arg.Value); arg.IsVar && !ok {
				return one(undefined(arg.Value, arg.Pos))
			}
		}
		return nil

	case *ast.Assignment:
		return checkAssignment(s, table)
	}
	return nil
}

func one(d diag.Diagnostic) []diag.Diagnostic { return []diag.Diagnostic{d} }

func undefined(name string, pos token.Pos) diag.Diagnostic {
	return diag.Errorf(pos, "Variable '%s' no definida", name)
}

func incompatible(pos token.Pos) diag.Diagnostic {
	return diag.Errorf(pos, "Tipos incompatibles")
}

func checkAssignment(s *ast.Assignment, table *SymbolTable) []diag.Diagnostic {
	target, ok := table.Lookup(s.Name)
	if !ok {
		return one(undefined(s.Name, s.NamePos))
	}

	// A single literal or variable must have exactly the target type: there
	// is no conversion from Entero to Real (quirk R10 in the spec, kept).
	var valueType ast.Type
	switch v := s.Value.(type) {
	case *ast.IntLit:
		valueType = ast.TypeInt
	case *ast.RealLit:
		valueType = ast.TypeReal
	case *ast.TextLit:
		valueType = ast.TypeText
	case *ast.BoolLit:
		valueType = ast.TypeBool
	case *ast.Ident:
		typ, ok := table.Lookup(v.Name)
		if !ok {
			return one(undefined(v.Name, v.Pos))
		}
		valueType = typ
	default:
		return checkOperation(s, target, table)
	}

	if valueType != target {
		return one(incompatible(s.ValuePos))
	}
	return nil
}

func checkOperation(s *ast.Assignment, target ast.Type, table *SymbolTable) []diag.Diagnostic {
	if text := firstText(s.Value); text != nil {
		return one(diag.Errorf(text.Pos, "No se puede usar Texto en operaciones matemáticas"))
	}

	var diags []diag.Diagnostic
	usesReal := false

	ast.Walk(s.Value, func(e ast.Expr) {
		switch v := e.(type) {
		case *ast.RealLit:
			usesReal = true
		case *ast.Ident:
			typ, ok := table.Lookup(v.Name)
			switch {
			case !ok:
				diags = append(diags, undefined(v.Name, v.Pos))
			case !typ.IsNumeric():
				diags = append(diags, diag.Errorf(v.Pos, "Variable '%s' incompatible en operación matemática", v.Name))
			case typ == ast.TypeReal:
				usesReal = true
			}
		}
	})

	switch {
	case !target.IsNumeric():
		diags = append(diags, diag.Errorf(s.ValuePos, "No se puede asignar operación matemática a '%s'", target))
	case target == ast.TypeInt && usesReal && len(diags) == 0:
		// An operation with a Real gives a Real, which does not fit in an
		// Entero (quirk R8 in the spec, fixed). Dividing two Enteros still
		// gives decimals (quirk R1, kept).
		diags = append(diags, incompatible(s.ValuePos))
	}

	return diags
}

// firstText returns the first text literal in e, in source order, or nil.
func firstText(e ast.Expr) *ast.TextLit {
	var found *ast.TextLit
	ast.Walk(e, func(e ast.Expr) {
		if t, ok := e.(*ast.TextLit); ok && found == nil {
			found = t
		}
	})
	return found
}
