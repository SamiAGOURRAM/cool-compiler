package semant

import (
	"github.com/SamiAGOURRAM/cool-compiler/ast"
)

// scope maps names to their declared types, innermost scope first.
type scope struct {
	vars   map[string]string
	parent *scope
}

func (s *scope) lookup(name string) (string, bool) {
	for ; s != nil; s = s.parent {
		if t, ok := s.vars[name]; ok {
			return t, true
		}
	}
	return "", false
}

func (s *scope) with(name, typ string) *scope {
	return &scope{vars: map[string]string{name: typ}, parent: s}
}

// classChecker checks the features of one class.
type classChecker struct {
	*checker
	cl *Class
}

func (c *checker) checkClass(cl *Class) {
	cc := &classChecker{checker: c, cl: cl}
	attrs := &scope{vars: map[string]string{}}
	for _, a := range cl.Attrs {
		attrs.vars[a.Name] = a.Type
	}
	for _, f := range cl.Def.Features {
		switch f := f.(type) {
		case *ast.Attribute:
			if !c.validType(f.Type, true) {
				c.errorf(f.Pos, "attribute %s has undefined type %s", f.Name, f.Type)
				continue
			}
			if f.Init != nil {
				t := cc.expr(f.Init, attrs)
				if !c.conforms(t, f.Type, cl.Name) {
					c.errorf(f.Pos, "attribute %s has type %s, but its initializer has type %s", f.Name, f.Type, t)
				}
			}
		case *ast.Method:
			cc.checkMethod(f, attrs)
		}
	}
}

func (cc *classChecker) checkMethod(m *ast.Method, attrs *scope) {
	env := &scope{vars: map[string]string{}, parent: attrs}
	for _, f := range m.Formals {
		switch {
		case f.Name == "self":
			cc.errorf(f.Pos, "a parameter cannot be named self")
		case env.vars[f.Name] != "":
			cc.errorf(f.Pos, "parameter %s is defined twice in method %s", f.Name, m.Name)
		case f.Type == SelfType:
			cc.errorf(f.Pos, "parameter %s cannot have type SELF_TYPE", f.Name)
		case !cc.validType(f.Type, false):
			cc.errorf(f.Pos, "parameter %s has undefined type %s", f.Name, f.Type)
		default:
			env.vars[f.Name] = f.Type
			continue
		}
		env.vars[f.Name] = errType // keep checking the body
	}
	ret := m.Return
	if !cc.validType(ret, true) {
		cc.errorf(m.Pos, "method %s has undefined return type %s", m.Name, ret)
		ret = errType
	}
	t := cc.expr(m.Body, env)
	if !cc.conforms(t, ret, cc.cl.Name) {
		cc.errorf(m.Pos, "method %s returns %s, but its body has type %s", m.Name, ret, t)
	}
}

// expr checks e, records its static type and returns it.
func (cc *classChecker) expr(e ast.Expr, env *scope) string {
	t := cc.typeOf(e, env)
	e.SetType(t)
	return t
}

func (cc *classChecker) typeOf(e ast.Expr, env *scope) string {
	self := cc.cl.Name
	switch e := e.(type) {
	case *ast.IntConst:
		return Int
	case *ast.StringConst:
		return String
	case *ast.BoolConst:
		return Bool

	case *ast.Object:
		if e.Name == "self" {
			return SelfType
		}
		if t, ok := env.lookup(e.Name); ok {
			return t
		}
		cc.errorf(e.Pos, "undefined name %s", e.Name)
		return errType

	case *ast.Assign:
		vt := cc.expr(e.Value, env)
		if e.Name == "self" {
			cc.errorf(e.Pos, "cannot assign to self")
			return vt
		}
		t, ok := env.lookup(e.Name)
		if !ok {
			cc.errorf(e.Pos, "assignment to undefined name %s", e.Name)
			return vt
		}
		if !cc.conforms(vt, t, self) {
			cc.errorf(e.Pos, "cannot assign a value of type %s to %s of type %s", vt, e.Name, t)
		}
		return vt

	case *ast.New:
		if e.Class == SelfType {
			return SelfType
		}
		if !cc.validType(e.Class, false) {
			cc.errorf(e.Pos, "new of undefined class %s", e.Class)
			return errType
		}
		return e.Class

	case *ast.Dispatch:
		return cc.dispatch(e, env)

	case *ast.If:
		if t := cc.expr(e.Cond, env); !is(t, Bool) {
			cc.errorf(e.Cond.At(), "if condition has type %s, not Bool", t)
		}
		return cc.join(cc.expr(e.Then, env), cc.expr(e.Else, env), self)

	case *ast.While:
		if t := cc.expr(e.Cond, env); !is(t, Bool) {
			cc.errorf(e.Cond.At(), "loop condition has type %s, not Bool", t)
		}
		cc.expr(e.Body, env)
		return Object

	case *ast.Block:
		var t string
		for _, x := range e.Exprs {
			t = cc.expr(x, env)
		}
		return t

	case *ast.Let:
		decl := e.Decl
		if !cc.validType(decl, true) {
			cc.errorf(e.Pos, "let variable %s has undefined type %s", e.Name, decl)
			decl = errType
		}
		if e.Init != nil {
			if t := cc.expr(e.Init, env); !cc.conforms(t, decl, self) {
				cc.errorf(e.Pos, "let variable %s has type %s, but its initializer has type %s", e.Name, decl, t)
			}
		}
		if e.Name == "self" {
			cc.errorf(e.Pos, "cannot bind self in a let")
		}
		return cc.expr(e.Body, env.with(e.Name, decl))

	case *ast.Case:
		cc.expr(e.Expr, env)
		seen := map[string]bool{}
		result := ""
		for _, b := range e.Branches {
			decl := b.Decl
			switch {
			case b.Name == "self":
				cc.errorf(b.Pos, "cannot bind self in a case branch")
			case decl == SelfType:
				cc.errorf(b.Pos, "a case branch cannot have type SELF_TYPE")
				decl = errType
			case !cc.validType(decl, false):
				cc.errorf(b.Pos, "case branch has undefined type %s", decl)
				decl = errType
			case seen[decl]:
				cc.errorf(b.Pos, "two case branches have type %s", decl)
			}
			seen[decl] = true
			t := cc.expr(b.Body, env.with(b.Name, decl))
			if result == "" {
				result = t
			} else {
				result = cc.join(result, t, self)
			}
		}
		return result

	case *ast.IsVoid:
		cc.expr(e.Expr, env)
		return Bool

	case *ast.Unary:
		t := cc.expr(e.Expr, env)
		if e.Op == "not" {
			if !is(t, Bool) {
				cc.errorf(e.Pos, "operand of not has type %s, not Bool", t)
			}
			return Bool
		}
		if !is(t, Int) {
			cc.errorf(e.Pos, "operand of ~ has type %s, not Int", t)
		}
		return Int

	case *ast.Binary:
		l, r := cc.expr(e.Left, env), cc.expr(e.Right, env)
		switch e.Op {
		case "=":
			if (isPrimitive(l) || isPrimitive(r)) && l != r && l != errType && r != errType {
				cc.errorf(e.Pos, "cannot compare %s with %s", l, r)
			}
			return Bool
		case "<", "<=":
			if !is(l, Int) || !is(r, Int) {
				cc.errorf(e.Pos, "operands of %s have types %s and %s, not Int", e.Op, l, r)
			}
			return Bool
		}
		if !is(l, Int) || !is(r, Int) {
			cc.errorf(e.Pos, "operands of %s have types %s and %s, not Int", e.Op, l, r)
		}
		return Int

	case *ast.NewArray:
		if t := cc.expr(e.Size, env); !is(t, Int) {
			cc.errorf(e.Pos, "array size has type %s, not Int", t)
		}
		if !cc.validType(e.Elem, false) {
			cc.errorf(e.Pos, "array of undefined type %s", e.Elem)
			return errType
		}
		return ast.ArrayType(e.Elem)

	case *ast.Index:
		return cc.index(e.Array, e.Index, env)

	case *ast.IndexAssign:
		elem := cc.index(e.Array, e.Index, env)
		vt := cc.expr(e.Value, env)
		if !cc.conforms(vt, elem, self) {
			cc.errorf(e.Pos, "cannot store a value of type %s in an array of %s", vt, elem)
		}
		return vt
	}
	panic("semant: unknown expression")
}

// index checks array[i] and returns the element type.
func (cc *classChecker) index(arr, idx ast.Expr, env *scope) string {
	at := cc.expr(arr, env)
	if t := cc.expr(idx, env); !is(t, Int) {
		cc.errorf(idx.At(), "array index has type %s, not Int", t)
	}
	elem := ast.ElemType(at)
	if elem == "" {
		cc.errorf(arr.At(), "indexing a value of type %s, which is not an array", at)
		return errType
	}
	return elem
}

func (cc *classChecker) dispatch(e *ast.Dispatch, env *scope) string {
	self := cc.cl.Name
	recv := SelfType
	if e.Recv != nil {
		recv = cc.expr(e.Recv, env)
	}
	var args []string
	for _, a := range e.Args {
		args = append(args, cc.expr(a, env))
	}
	lookup := runtimeClass(recv, self)
	if e.StaticType != "" {
		if !cc.validType(e.StaticType, false) {
			cc.errorf(e.Pos, "static dispatch to undefined class %s", e.StaticType)
			return errType
		}
		if !cc.conforms(recv, e.StaticType, self) {
			cc.errorf(e.Pos, "static dispatch to %s, but the receiver has type %s", e.StaticType, recv)
		}
		lookup = runtimeClass(e.StaticType, self)
	}
	cl := cc.table.byName[lookup]
	if cl == nil {
		return errType // the receiver's type was already reported
	}
	ref, _ := cl.Method(e.Method)
	if ref == nil {
		cc.errorf(e.Pos, "class %s has no method %s", lookup, e.Method)
		return errType
	}
	m := ref.Def
	if len(args) != len(m.Formals) {
		cc.errorf(e.Pos, "method %s takes %d arguments, but %d were given", e.Method, len(m.Formals), len(args))
	} else {
		for i, f := range m.Formals {
			if !cc.conforms(args[i], f.Type, self) {
				cc.errorf(e.Args[i].At(), "argument %d of %s has type %s, but parameter %s has type %s", i+1, e.Method, args[i], f.Name, f.Type)
			}
		}
	}
	if m.Return == SelfType {
		return recv
	}
	return m.Return
}

// is reports if t is want, or the error type (already reported).
func is(t, want string) bool { return t == want || t == errType }

func isPrimitive(t string) bool { return t == Int || t == String || t == Bool }
