// Package semant checks a Cool program: the class hierarchy, the features
// of each class and the type of each expression (sections 7 to 12 of the
// Cool manual). It records the static type of every expression in the tree
// and builds the class table that the code generator uses.
package semant

import (
	"fmt"
	"sort"

	"github.com/SamiAGOURRAM/cool-compiler/ast"
)

const (
	Object   = "Object"
	IO       = "IO"
	Int      = "Int"
	String   = "String"
	Bool     = "Bool"
	Array    = "Array" // runtime class of every Array[T] (array extension)
	SelfType = "SELF_TYPE"

	// errType is the type of an expression with an error already
	// reported. It conforms to every type, so one mistake gives one message.
	errType = "<error>"
)

// Error is a semantic error.
type Error struct {
	Pos ast.Pos
	Msg string
}

func (e *Error) Error() string { return fmt.Sprintf("%s:%d: %s", e.Pos.File, e.Pos.Line, e.Msg) }

// Class is a class with its full layout: attributes and methods including
// the inherited ones.
type Class struct {
	Name   string
	Parent string // "" for Object
	Def    *ast.Class
	Basic  bool // Object, IO, Int, String, Bool, Array
	Depth  int  // Object is 0
	Tag    int  // index in Table.Order

	// Attrs holds every attribute, inherited ones first: the object layout.
	Attrs []*ast.Attribute
	// VTable holds every method, inherited ones first. An override keeps
	// the slot of the method it replaces.
	VTable []*MethodRef

	slot map[string]int
}

// MethodRef is a method slot: the class whose body runs, and its definition.
type MethodRef struct {
	Impl string
	Def  *ast.Method
}

// Method returns the slot of method name in c, or -1.
func (c *Class) Method(name string) (*MethodRef, int) {
	if i, ok := c.slot[name]; ok {
		return c.VTable[i], i
	}
	return nil, -1
}

// Table is the class table of a checked program.
type Table struct {
	Order  []*Class // parents before children
	byName map[string]*Class
}

func (t *Table) Class(name string) *Class { return t.byName[name] }

// basicClasses returns the definitions of the built-in classes. Their
// methods have no body: the runtime implements them.
func basicClasses() []*ast.Class {
	pos := ast.Pos{File: "<basic>"}
	m := func(name, ret string, formals ...string) ast.Feature {
		meth := &ast.Method{Pos: pos, Name: name, Return: ret}
		for i := 0; i < len(formals); i += 2 {
			meth.Formals = append(meth.Formals, &ast.Formal{Pos: pos, Name: formals[i], Type: formals[i+1]})
		}
		return meth
	}
	return []*ast.Class{
		{Pos: pos, Name: Object, Features: []ast.Feature{
			m("abort", Object), m("type_name", String), m("copy", SelfType)}},
		{Pos: pos, Name: IO, Parent: Object, Features: []ast.Feature{
			m("out_string", SelfType, "x", String), m("out_int", SelfType, "x", Int),
			m("in_string", String), m("in_int", Int)}},
		{Pos: pos, Name: Int, Parent: Object},
		{Pos: pos, Name: Bool, Parent: Object},
		{Pos: pos, Name: String, Parent: Object, Features: []ast.Feature{
			m("length", Int), m("concat", String, "s", String), m("substr", String, "i", Int, "l", Int)}},
		{Pos: pos, Name: Array, Parent: Object, Features: []ast.Feature{m("length", Int)}},
	}
}

type checker struct {
	errs  []error
	table *Table
}

func (c *checker) errorf(pos ast.Pos, format string, args ...any) {
	c.errs = append(c.errs, &Error{Pos: pos, Msg: fmt.Sprintf(format, args...)})
}

// Check checks prog, records the static type of each expression, and
// returns the class table, or the errors found (sorted by position).
func Check(prog *ast.Program) (*Table, []error) {
	c := &checker{table: &Table{byName: map[string]*Class{}}}
	if c.buildHierarchy(prog) {
		c.buildLayouts()
		c.checkMain(prog)
		for _, cl := range c.table.Order {
			if !cl.Basic {
				c.checkClass(cl)
			}
		}
	}
	if len(c.errs) > 0 {
		sort.SliceStable(c.errs, func(i, j int) bool {
			a, b := c.errs[i].(*Error).Pos, c.errs[j].(*Error).Pos
			if a.File != b.File {
				return a.File < b.File
			}
			return a.Line < b.Line
		})
		return nil, c.errs
	}
	return c.table, nil
}

// buildHierarchy registers the classes and checks inheritance. It returns
// false if the hierarchy is broken; later checks would only add noise.
func (c *checker) buildHierarchy(prog *ast.Program) bool {
	defs := map[string]*ast.Class{}
	for _, b := range basicClasses() {
		defs[b.Name] = b
	}
	ok := true
	for _, cl := range prog.Classes {
		switch {
		case cl.Name == SelfType || cl.Name == Array || isBasic(cl.Name):
			c.errorf(cl.Pos, "cannot redefine basic class %s", cl.Name)
			ok = false
		case defs[cl.Name] != nil:
			c.errorf(cl.Pos, "class %s is defined twice", cl.Name)
			ok = false
		default:
			defs[cl.Name] = cl
		}
	}
	for _, cl := range prog.Classes {
		if defs[cl.Name] != cl {
			continue
		}
		switch p := cl.Parent; {
		case p == Int || p == String || p == Bool || p == SelfType || p == Array:
			c.errorf(cl.Pos, "class %s cannot inherit from %s", cl.Name, p)
			ok = false
		case defs[p] == nil:
			c.errorf(cl.Pos, "class %s inherits from undefined class %s", cl.Name, p)
			ok = false
		}
	}
	if !ok {
		return false
	}
	// Detect cycles, then order parents before children.
	state := map[string]int{} // 0 new, 1 on the path, 2 done
	var visit func(name string) bool
	var order []string
	visit = func(name string) bool {
		switch state[name] {
		case 1:
			return false
		case 2:
			return true
		}
		state[name] = 1
		if p := defs[name].Parent; p != "" && !visit(p) {
			return false
		}
		state[name] = 2
		order = append(order, name)
		return true
	}
	// Basic classes first, then user classes in source order: stable tags.
	for _, b := range basicClasses() {
		visit(b.Name)
	}
	for _, cl := range prog.Classes {
		if defs[cl.Name] == cl && !visit(cl.Name) {
			c.errorf(cl.Pos, "class %s is part of an inheritance cycle", cl.Name)
			return false
		}
	}
	for i, name := range order {
		d := defs[name]
		cl := &Class{Name: name, Parent: d.Parent, Def: d, Basic: d.Pos.File == "<basic>", Tag: i, slot: map[string]int{}}
		if name != Object {
			cl.Depth = c.table.byName[d.Parent].Depth + 1
		}
		c.table.Order = append(c.table.Order, cl)
		c.table.byName[name] = cl
	}
	return true
}

func isBasic(name string) bool {
	return name == Object || name == IO || name == Int || name == String || name == Bool
}

// buildLayouts builds the attribute list and the vtable of each class and
// checks feature redefinitions.
func (c *checker) buildLayouts() {
	for _, cl := range c.table.Order {
		var parent *Class
		if cl.Parent != "" {
			parent = c.table.byName[cl.Parent]
			cl.Attrs = append(cl.Attrs, parent.Attrs...)
			cl.VTable = append(cl.VTable, parent.VTable...)
			for k, v := range parent.slot {
				cl.slot[k] = v
			}
		}
		own := map[string]bool{}
		for _, f := range cl.Def.Features {
			switch f := f.(type) {
			case *ast.Attribute:
				switch {
				case f.Name == "self":
					c.errorf(f.Pos, "an attribute cannot be named self")
				case own[f.Name]:
					c.errorf(f.Pos, "attribute %s is defined twice in class %s", f.Name, cl.Name)
				case parent != nil && hasAttr(parent, f.Name):
					c.errorf(f.Pos, "attribute %s is already defined in a parent of class %s", f.Name, cl.Name)
				default:
					own[f.Name] = true
					cl.Attrs = append(cl.Attrs, f)
				}
			case *ast.Method:
				if own["()"+f.Name] {
					c.errorf(f.Pos, "method %s is defined twice in class %s", f.Name, cl.Name)
					continue
				}
				own["()"+f.Name] = true
				ref := &MethodRef{Impl: cl.Name, Def: f}
				if i, ok := cl.slot[f.Name]; ok {
					c.checkOverride(f, cl.VTable[i].Def)
					cl.VTable[i] = ref
				} else {
					cl.slot[f.Name] = len(cl.VTable)
					cl.VTable = append(cl.VTable, ref)
				}
			}
		}
	}
}

func hasAttr(cl *Class, name string) bool {
	for _, a := range cl.Attrs {
		if a.Name == name {
			return true
		}
	}
	return false
}

func (c *checker) checkOverride(m, old *ast.Method) {
	if len(m.Formals) != len(old.Formals) {
		c.errorf(m.Pos, "method %s overrides a method with %d parameters, but has %d", m.Name, len(old.Formals), len(m.Formals))
		return
	}
	for i, f := range m.Formals {
		if f.Type != old.Formals[i].Type {
			c.errorf(f.Pos, "parameter %s of method %s has type %s, but the overridden method has %s", f.Name, m.Name, f.Type, old.Formals[i].Type)
		}
	}
	if m.Return != old.Return {
		c.errorf(m.Pos, "method %s returns %s, but the overridden method returns %s", m.Name, m.Return, old.Return)
	}
}

func (c *checker) checkMain(prog *ast.Program) {
	main := c.table.byName["Main"]
	if main == nil {
		c.errorf(prog.Classes[0].Pos, "class Main is not defined")
		return
	}
	ref, _ := main.Method("main")
	switch {
	case ref == nil:
		c.errorf(main.Def.Pos, "class Main has no method main")
	case len(ref.Def.Formals) != 0:
		c.errorf(ref.Def.Pos, "method main must take no parameters")
	}
}

// validType reports if t names a type. SELF_TYPE is valid only if allowSelf.
func (c *checker) validType(t string, allowSelf bool) bool {
	if t == SelfType {
		return allowSelf
	}
	if elem := ast.ElemType(t); elem != "" {
		return c.validType(elem, false)
	}
	return t != Array && c.table.byName[t] != nil
}

// runtimeClass maps a static type to the class whose methods it has.
func runtimeClass(t, self string) string {
	if t == SelfType {
		return self
	}
	if ast.ElemType(t) != "" {
		return Array
	}
	return t
}

// conforms reports if type a conforms to type b inside class self.
func (c *checker) conforms(a, b, self string) bool {
	if a == b || a == errType || b == errType {
		return true
	}
	if b == SelfType {
		return false
	}
	if a == SelfType {
		a = self
	}
	if ast.ElemType(a) != "" || ast.ElemType(b) != "" {
		return a == b || b == Object
	}
	for cl := c.table.byName[a]; cl != nil; cl = c.table.byName[cl.Parent] {
		if cl.Name == b {
			return true
		}
	}
	return false
}

// join returns the least type both a and b conform to.
func (c *checker) join(a, b, self string) string {
	switch {
	case a == b, b == errType:
		return a
	case a == errType:
		return b
	}
	a, b = runtimeOrSelf(a, self), runtimeOrSelf(b, self)
	if a == b {
		return a
	}
	if ast.ElemType(a) != "" || ast.ElemType(b) != "" {
		return Object
	}
	ancestors := map[string]bool{}
	for cl := c.table.byName[a]; cl != nil; cl = c.table.byName[cl.Parent] {
		ancestors[cl.Name] = true
	}
	for cl := c.table.byName[b]; cl != nil; cl = c.table.byName[cl.Parent] {
		if ancestors[cl.Name] {
			return cl.Name
		}
	}
	return Object
}

func runtimeOrSelf(t, self string) string {
	if t == SelfType {
		return self
	}
	return t
}
