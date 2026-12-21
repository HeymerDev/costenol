// Package checker validates variables and types, statement by statement,
// filling the symbol table as declarations appear.
package checker

import (
	"github.com/HeymerDev/costenol/v2/internal/ast"
	"github.com/HeymerDev/costenol/v2/internal/diag"
	"github.com/HeymerDev/costenol/v2/internal/token"
)

// SymbolTable holds the type of every declared variable and whether it has
// received a value yet. There is a single global scope.
type SymbolTable struct {
	types    map[string]ast.Type
	assigned map[string]bool
}

// NewSymbolTable returns an empty table.
func NewSymbolTable() *SymbolTable {
	return &SymbolTable{types: map[string]ast.Type{}, assigned: map[string]bool{}}
}

// HasValue reports whether a variable has been assigned or captured.
// Programs run top to bottom without jumps, so this is known at compile time.
func (t *SymbolTable) HasValue(name string) bool { return t.assigned[name] }

// AssumeValue marks a variable as having a value. The compiler uses it for
// an assignment line it could not parse, so later lines do not report
// "no tiene valor" as a side effect of that syntax error.
func (t *SymbolTable) AssumeValue(name string) {
	if _, ok := t.types[name]; ok {
		t.assigned[name] = true
	}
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
		if isReserved(s.Name) {
			return one(reservedWord(s.Name, s.NamePos))
		}
		if _, exists := table.types[s.Name]; exists {
			return one(diag.Errorf(s.NamePos, "La variable '%s' ya fue declarada", s.Name))
		}
		table.types[s.Name] = s.Type
		return nil

	case *ast.Capture:
		if isReserved(s.Name) {
			return one(reservedWord(s.Name, s.NamePos))
		}
		typ, ok := table.Lookup(s.Name)
		if !ok {
			return one(undefined(s.Name, s.NamePos))
		}
		table.assigned[s.Name] = true
		if typ != s.Type {
			return one(diag.Errorf(s.TypePos, "La captura no corresponde al tipo '%s'", typ))
		}
		return nil

	case *ast.Print:
		// Only the first problem is reported, like the original CLI.
		for _, arg := range s.Args {
			if !arg.IsVar {
				continue
			}
			if isReserved(arg.Value) {
				return one(reservedWord(arg.Value, arg.Pos))
			}
			if _, ok := table.Lookup(arg.Value); !ok {
				return one(undefined(arg.Value, arg.Pos))
			}
			if !table.HasValue(arg.Value) {
				return one(noValue(arg.Value, arg.Pos))
			}
		}
		return nil

	case *ast.Assignment:
		return checkAssignment(s, table)
	}
	return nil
}

func one(d diag.Diagnostic) []diag.Diagnostic { return []diag.Diagnostic{d} }

// reservedWords cannot be used as variable names (quirk R11 in the spec,
// fixed).
var reservedWords = map[string]bool{
	"verdadero": true, "falso": true,
	"Mensaje": true, "Captura": true,
	"Entero": true, "Real": true, "Texto": true, "Logico": true,
}

func isReserved(name string) bool { return reservedWords[name] }

func reservedWord(name string, pos token.Pos) diag.Diagnostic {
	return diag.Errorf(pos, "'%s' es una palabra reservada", name)
}

func undefined(name string, pos token.Pos) diag.Diagnostic {
	return diag.Errorf(pos, "Variable '%s' no definida", name)
}

// noValue reports a variable used before it was assigned or captured
// (quirk R4 in the spec, fixed: it used to print null).
func noValue(name string, pos token.Pos) diag.Diagnostic {
	return diag.Errorf(pos, "La variable '%s' no tiene valor", name)
}

func incompatible(pos token.Pos) diag.Diagnostic {
	return diag.Errorf(pos, "Tipos incompatibles")
}

func checkAssignment(s *ast.Assignment, table *SymbolTable) []diag.Diagnostic {
	if isReserved(s.Name) {
		return one(reservedWord(s.Name, s.NamePos))
	}
	target, ok := table.Lookup(s.Name)
	if !ok {
		return one(undefined(s.Name, s.NamePos))
	}
	// The target has a value after this line, even if the line has errors,
	// so one mistake does not cause more on the following lines.
	defer func() { table.assigned[s.Name] = true }()

	// A single literal or variable must have the target type, except that an
	// Entero can be stored in a Real (quirk R10 in the spec, fixed).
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
		if isReserved(v.Name) {
			return one(reservedWord(v.Name, v.Pos))
		}
		typ, ok := table.Lookup(v.Name)
		if !ok {
			return one(undefined(v.Name, v.Pos))
		}
		if !table.HasValue(v.Name) {
			return one(noValue(v.Name, v.Pos))
		}
		valueType = typ
	default:
		return checkOperation(s, target, table)
	}

	if valueType != target && !(valueType == ast.TypeInt && target == ast.TypeReal) {
		return one(incompatible(s.ValuePos))
	}
	return nil
}

func checkOperation(s *ast.Assignment, target ast.Type, table *SymbolTable) []diag.Diagnostic {
	if text := firstText(s.Value); text != nil {
		return one(diag.Errorf(text.Pos, "No se puede usar Texto en operaciones matemáticas"))
	}
	if b := firstBool(s.Value); b != nil {
		return one(diag.Errorf(b.Pos, "No se puede usar Logico en operaciones matemáticas"))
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
			case isReserved(v.Name):
				diags = append(diags, reservedWord(v.Name, v.Pos))
			case !ok:
				diags = append(diags, undefined(v.Name, v.Pos))
			case !typ.IsNumeric():
				diags = append(diags, diag.Errorf(v.Pos, "Variable '%s' incompatible en operación matemática", v.Name))
			case !table.HasValue(v.Name):
				diags = append(diags, noValue(v.Name, v.Pos))
			}
			if typ == ast.TypeReal {
				usesReal = true
			}
		}
	})

	switch {
	case !target.IsNumeric():
		diags = append(diags, diag.Errorf(s.ValuePos, "No se puede asignar operación matemática a '%s'", target))
	case target == ast.TypeInt && usesReal && len(diags) == 0:
		// An operation with a Real gives a Real, which does not fit in an
		// Entero (quirk R8 in the spec, fixed). An operation with only
		// Enteros gives an Entero, division included (quirk R1, fixed).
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

// firstBool returns the first verdadero or falso in e, in source order, or nil.
func firstBool(e ast.Expr) *ast.BoolLit {
	var found *ast.BoolLit
	ast.Walk(e, func(e ast.Expr) {
		if b, ok := e.(*ast.BoolLit); ok && found == nil {
			found = b
		}
	})
	return found
}
