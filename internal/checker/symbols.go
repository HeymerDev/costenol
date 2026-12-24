package checker

import "github.com/HeymerDev/costenol/v2/internal/ast"

// valueState says whether a variable has received a value at a point of the
// program.
type valueState int

const (
	noValue    valueState = iota
	maybeValue            // only in some branches of a Si
	hasValue
)

// SymbolTable holds the variables that can be used at a point of the
// program. A variable declared inside a block disappears when it ends.
type SymbolTable struct {
	types  map[string]ast.Type
	values map[string]valueState
}

// NewSymbolTable returns an empty table.
func NewSymbolTable() *SymbolTable {
	return &SymbolTable{types: map[string]ast.Type{}, values: map[string]valueState{}}
}

// Lookup returns the type of a declared variable.
func (t *SymbolTable) Lookup(name string) (ast.Type, bool) {
	typ, ok := t.types[name]
	return typ, ok
}

func (t *SymbolTable) declare(name string, typ ast.Type) {
	t.types[name] = typ
	t.values[name] = noValue
}

// assign records that a variable has a value from here on.
func (t *SymbolTable) assign(name string) {
	if _, ok := t.types[name]; ok {
		t.values[name] = hasValue
	}
}

// clone copies the table, so each branch of a Si starts from the same point.
func (t *SymbolTable) clone() *SymbolTable {
	c := NewSymbolTable()
	for name, typ := range t.types {
		c.types[name] = typ
		c.values[name] = t.values[name]
	}
	return c
}

// merge updates the table after a Si whose branches ended as a and b. Only
// the variables that existed before the Si remain.
func (t *SymbolTable) merge(a, b *SymbolTable) {
	for name := range t.types {
		x, y := a.values[name], b.values[name]
		if x != y {
			x = maybeValue
		}
		t.values[name] = x
	}
}

// assumeValues treats the variables that may have a value as if they had it.
func (t *SymbolTable) assumeValues() {
	for name, value := range t.values {
		if value == maybeValue {
			t.values[name] = hasValue
		}
	}
}
