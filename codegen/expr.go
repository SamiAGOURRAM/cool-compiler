package codegen

import (
	"fmt"
	"sort"
	"strings"

	"github.com/SamiAGOURRAM/cool-compiler/ast"
	"github.com/SamiAGOURRAM/cool-compiler/semant"
)

// value is an LLVM operand and its LLVM type (i32, i1 or ptr).
type value struct{ op, ty string }

// local is a let variable, formal or case variable: a stack slot.
type local struct {
	name, ptr, typ string
	next           *local
}

// fn builds the body of one function.
type fn struct {
	g       *Gen
	cls     *semant.Class
	allocas strings.Builder
	body    strings.Builder
	n       int
	block   string // label of the current block, for phi nodes
	vars    *local
}

func (g *Gen) newFunc(c *semant.Class) *fn { return &fn{g: g, cls: c, block: "entry"} }

func (f *fn) emit(format string, args ...any) {
	f.body.WriteString("  ")
	fmt.Fprintf(&f.body, format, args...)
	f.body.WriteString("\n")
}

func (f *fn) tmp() string { f.n++; return fmt.Sprintf("%%t%d", f.n) }

func (f *fn) label(hint string) string { f.n++; return fmt.Sprintf("L%d.%s", f.n, hint) }

func (f *fn) start(label string) {
	fmt.Fprintf(&f.body, "%s:\n", label)
	f.block = label
}

// alloca reserves a stack slot in the entry block, so loops do not grow
// the stack.
func (f *fn) alloca(ty string) string {
	f.n++
	name := fmt.Sprintf("%%v%d", f.n)
	fmt.Fprintf(&f.allocas, "  %s = alloca %s\n", name, ty)
	return name
}

func (f *fn) call(ret, callee string, args ...string) string {
	if ret == "void" {
		f.emit("call void %s(%s)", callee, strings.Join(args, ", "))
		return ""
	}
	t := f.tmp()
	f.emit("%s = call %s %s(%s)", t, ret, callee, strings.Join(args, ", "))
	return t
}

// fail emits a call to a runtime error when cond is true, and continues
// in a new block when it is false.
func (f *fn) failIf(cond string, pos ast.Pos, msg string) {
	bad, ok := f.label("error"), f.label("ok")
	f.emit("br i1 %s, label %%%s, label %%%s", cond, bad, ok)
	f.start(bad)
	f.emit("call void @cool_error(ptr %s, ptr %s)", f.g.cstr(loc(pos)), f.g.cstr(msg))
	f.emit("unreachable")
	f.start(ok)
}

func (f *fn) checkVoid(v value, pos ast.Pos, msg string) {
	t := f.tmp()
	f.emit("%s = icmp eq ptr %s, null", t, v.op)
	f.failIf(t, pos, msg)
}

// coerce converts v from static type from to static type to: boxing or
// unboxing an Int or a Bool when their representations differ.
func (f *fn) coerce(v value, from, to string) value {
	rf, rt := repr(from), repr(to)
	switch {
	case rf == rt:
		return v
	case rt == "ptr" && rf == "i32":
		return value{f.call("ptr", "@cool_box_int", "i32 "+v.op), "ptr"}
	case rt == "ptr" && rf == "i1":
		z := f.tmp()
		f.emit("%s = zext i1 %s to i32", z, v.op)
		return value{f.call("ptr", "@cool_box_bool", "i32 "+z), "ptr"}
	}
	box := "%IntBox"
	if rt == "i1" {
		box = "%BoolBox"
	}
	p, t := f.tmp(), f.tmp()
	f.emit("%s = getelementptr %s, ptr %s, i32 0, i32 1", p, box, v.op)
	f.emit("%s = load %s, ptr %s", t, rt, p)
	return value{t, rt}
}

// defaultValue is the initial value of a variable of type t.
func (f *fn) defaultValue(t string) value {
	switch t {
	case semant.Int:
		return value{"0", "i32"}
	case semant.Bool:
		return value{"false", "i1"}
	case semant.String:
		return value{f.g.str(""), "ptr"}
	}
	return value{"null", "ptr"}
}

// lookup returns the slot of a variable and its declared type.
func (f *fn) lookup(name string) (string, string) {
	for l := f.vars; l != nil; l = l.next {
		if l.name == name {
			return l.ptr, l.typ
		}
	}
	for _, a := range f.cls.Attrs {
		if a.Name == name {
			return f.attrPtr(name), a.Type
		}
	}
	panic("codegen: unknown name " + name)
}

func (f *fn) attrPtr(name string) string {
	for i, a := range f.cls.Attrs {
		if a.Name == name {
			p := f.tmp()
			f.emit("%s = getelementptr %s, ptr %%self, i32 0, i32 %d", p, structType(f.cls.Name), i+1)
			return p
		}
	}
	panic("codegen: unknown attribute " + name)
}

func (f *fn) expr(e ast.Expr) value {
	switch e := e.(type) {
	case *ast.IntConst:
		return value{fmt.Sprint(e.Value), "i32"}
	case *ast.BoolConst:
		return value{fmt.Sprint(e.Value), "i1"}
	case *ast.StringConst:
		return value{f.g.str(e.Value), "ptr"}

	case *ast.Object:
		if e.Name == "self" {
			return value{"%self", "ptr"}
		}
		ptr, typ := f.lookup(e.Name)
		t := f.tmp()
		f.emit("%s = load %s, ptr %s", t, repr(typ), ptr)
		return value{t, repr(typ)}

	case *ast.Assign:
		v := f.expr(e.Value)
		ptr, typ := f.lookup(e.Name)
		s := f.coerce(v, e.Value.Type(), typ)
		f.emit("store %s %s, ptr %s", s.ty, s.op, ptr)
		return v

	case *ast.New:
		switch e.Class {
		case semant.SelfType:
			d, slot, ctor := f.tmp(), f.tmp(), f.tmp()
			f.emit("%s = load ptr, ptr %%self", d)
			f.emit("%s = getelementptr %%Desc, ptr %s, i32 0, i32 4", slot, d)
			f.emit("%s = load ptr, ptr %s", ctor, slot)
			return value{f.call("ptr", ctor), "ptr"}
		case semant.Int, semant.Bool, semant.String:
			return f.defaultValue(e.Class)
		}
		return value{f.call("ptr", fmt.Sprintf("@\"new.%s\"", e.Class)), "ptr"}

	case *ast.Dispatch:
		return f.dispatch(e)

	case *ast.If:
		c := f.expr(e.Cond)
		thenL, elseL, end := f.label("then"), f.label("else"), f.label("fi")
		f.emit("br i1 %s, label %%%s, label %%%s", c.op, thenL, elseL)
		f.start(thenL)
		tv := f.coerce(f.expr(e.Then), e.Then.Type(), e.Type())
		tb := f.block
		f.emit("br label %%%s", end)
		f.start(elseL)
		ev := f.coerce(f.expr(e.Else), e.Else.Type(), e.Type())
		eb := f.block
		f.emit("br label %%%s", end)
		f.start(end)
		t := f.tmp()
		f.emit("%s = phi %s [ %s, %%%s ], [ %s, %%%s ]", t, tv.ty, tv.op, tb, ev.op, eb)
		return value{t, tv.ty}

	case *ast.While:
		head, body, end := f.label("loop"), f.label("body"), f.label("pool")
		f.emit("br label %%%s", head)
		f.start(head)
		c := f.expr(e.Cond)
		f.emit("br i1 %s, label %%%s, label %%%s", c.op, body, end)
		f.start(body)
		f.expr(e.Body)
		f.emit("br label %%%s", head)
		f.start(end)
		return value{"null", "ptr"}

	case *ast.Block:
		var v value
		for _, x := range e.Exprs {
			v = f.expr(x)
		}
		return v

	case *ast.Let:
		v := f.defaultValue(e.Decl)
		if e.Init != nil {
			v = f.coerce(f.expr(e.Init), e.Init.Type(), e.Decl)
		}
		slot := f.alloca(repr(e.Decl))
		f.emit("store %s %s, ptr %s", v.ty, v.op, slot)
		saved := f.vars
		f.vars = &local{name: e.Name, ptr: slot, typ: e.Decl, next: f.vars}
		body := f.expr(e.Body)
		f.vars = saved
		return body

	case *ast.Case:
		return f.caseExpr(e)

	case *ast.IsVoid:
		v := f.expr(e.Expr)
		if v.ty != "ptr" {
			return value{"false", "i1"}
		}
		t := f.tmp()
		f.emit("%s = icmp eq ptr %s, null", t, v.op)
		return value{t, "i1"}

	case *ast.Unary:
		v := f.expr(e.Expr)
		t := f.tmp()
		if e.Op == "not" {
			f.emit("%s = xor i1 %s, true", t, v.op)
			return value{t, "i1"}
		}
		f.emit("%s = sub i32 0, %s", t, v.op)
		return value{t, "i32"}

	case *ast.Binary:
		return f.binary(e)

	case *ast.NewArray:
		size := f.expr(e.Size)
		elemSize := map[string]int{"i32": 4, "i1": 1, "ptr": 8}[repr(e.Elem)]
		fill := "null"
		if e.Elem == semant.String {
			fill = f.g.str("")
		}
		return value{f.call("ptr", "@cool_array_new", "i32 "+size.op, fmt.Sprintf("i32 %d", elemSize), "ptr "+fill, "ptr "+f.g.cstr(loc(e.Pos))), "ptr"}

	case *ast.Index:
		p := f.elemPtr(e.Array, e.Index, e.Pos)
		elem := ast.ElemType(e.Array.Type())
		t := f.tmp()
		f.emit("%s = load %s, ptr %s", t, repr(elem), p)
		return value{t, repr(elem)}

	case *ast.IndexAssign:
		p := f.elemPtr(e.Array, e.Index, e.Pos)
		v := f.expr(e.Value)
		s := f.coerce(v, e.Value.Type(), ast.ElemType(e.Array.Type()))
		f.emit("store %s %s, ptr %s", s.ty, s.op, p)
		return v
	}
	panic(fmt.Sprintf("codegen: unknown expression %T", e))
}

// elemPtr evaluates array[index] up to the address of the element, with
// the void and bounds checks.
func (f *fn) elemPtr(arr, idx ast.Expr, pos ast.Pos) string {
	a := f.expr(arr)
	i := f.expr(idx)
	f.checkVoid(a, pos, "indexing a void array")
	lp, n, out := f.tmp(), f.tmp(), f.tmp()
	f.emit("%s = getelementptr %%Str, ptr %s, i32 0, i32 1", lp, a.op)
	f.emit("%s = load i32, ptr %s", n, lp)
	f.emit("%s = icmp uge i32 %s, %s", out, i.op, n) // unsigned: a negative index is out too
	f.failIf(out, pos, "array index out of bounds")
	dp, data, p := f.tmp(), f.tmp(), f.tmp()
	f.emit("%s = getelementptr %%Str, ptr %s, i32 0, i32 2", dp, a.op)
	f.emit("%s = load ptr, ptr %s", data, dp)
	f.emit("%s = getelementptr %s, ptr %s, i32 %s", p, repr(ast.ElemType(arr.Type())), data, i.op)
	return p
}

func (f *fn) binary(e *ast.Binary) value {
	l, r := f.expr(e.Left), f.expr(e.Right)
	if e.Op == "/" { // the runtime checks for zero and for INT_MIN / -1
		return value{f.call("i32", "@cool_div", "i32 "+l.op, "i32 "+r.op, "ptr "+f.g.cstr(loc(e.Pos))), "i32"}
	}
	t := f.tmp()
	switch e.Op {
	case "+":
		f.emit("%s = add i32 %s, %s", t, l.op, r.op)
	case "-":
		f.emit("%s = sub i32 %s, %s", t, l.op, r.op)
	case "*":
		f.emit("%s = mul i32 %s, %s", t, l.op, r.op)
	case "<":
		f.emit("%s = icmp slt i32 %s, %s", t, l.op, r.op)
		return value{t, "i1"}
	case "<=":
		f.emit("%s = icmp sle i32 %s, %s", t, l.op, r.op)
		return value{t, "i1"}
	case "=":
		if l.ty != "ptr" && l.ty == r.ty {
			f.emit("%s = icmp eq %s %s, %s", t, l.ty, l.op, r.op)
			return value{t, "i1"}
		}
		// Objects: same object, or equal values of the same basic class.
		lo := f.coerce(l, e.Left.Type(), semant.Object)
		ro := f.coerce(r, e.Right.Type(), semant.Object)
		eq := f.call("i32", "@cool_equals", "ptr "+lo.op, "ptr "+ro.op)
		f.emit("%s = icmp ne i32 %s, 0", t, eq)
		return value{t, "i1"}
	}
	return value{t, "i32"}
}

func (f *fn) dispatch(e *ast.Dispatch) value {
	// Arguments are evaluated first, left to right, then the receiver.
	recvType := semant.SelfType
	if e.Recv != nil {
		recvType = e.Recv.Type()
	}
	className := e.StaticType
	if className == "" {
		className = recvType
	}
	switch {
	case className == semant.SelfType:
		className = f.cls.Name
	case ast.ElemType(className) != "":
		className = semant.Array
	}
	ref, slot := f.g.t.Class(className).Method(e.Method)
	ret, params := signature(ref.Def)

	args := []string{""}
	for i, a := range e.Args {
		v := f.coerce(f.expr(a), a.Type(), ref.Def.Formals[i].Type)
		args = append(args, params[i+1]+" "+v.op)
	}
	recv := value{"%self", "ptr"}
	if e.Recv != nil {
		recv = f.coerce(f.expr(e.Recv), recvType, semant.Object)
		if repr(recvType) == "ptr" && recvType != semant.SelfType {
			f.checkVoid(recv, e.Pos, "dispatch of "+e.Method+" to void")
		}
	}
	args[0] = "ptr " + recv.op

	callee := methodSymbol(ref)
	if e.StaticType == "" {
		d, sp, fp := f.tmp(), f.tmp(), f.tmp()
		f.emit("%s = load ptr, ptr %s", d, recv.op)
		f.emit("%s = getelementptr %%Desc, ptr %s, i32 0, i32 5, i32 %d", sp, d, slot)
		f.emit("%s = load ptr, ptr %s", fp, sp)
		callee = fp
	}
	res := value{f.call(ret, callee, args...), ret}
	if ref.Def.Return == semant.SelfType {
		// The result is the receiver's own class: unbox if it is an Int or a Bool.
		return f.coerce(res, semant.Object, e.Type())
	}
	return res
}

// caseExpr tests the branches from the most specific class to the least:
// the first branch whose class is an ancestor of the dynamic class is the
// closest one.
func (f *fn) caseExpr(e *ast.Case) value {
	obj := f.coerce(f.expr(e.Expr), e.Expr.Type(), semant.Object)
	f.checkVoid(obj, e.Pos, "case on void")
	d := f.tmp()
	f.emit("%s = load ptr, ptr %s", d, obj.op)

	branches := append([]*ast.Branch(nil), e.Branches...)
	sort.SliceStable(branches, func(i, j int) bool {
		return f.g.t.Class(branches[i].Decl).Depth > f.g.t.Class(branches[j].Decl).Depth
	})
	end := f.label("esac")
	resTy := repr(e.Type())
	var phis []string
	for _, b := range branches {
		hit, miss := f.label("branch"), f.label("next")
		r := f.call("i32", "@cool_is_subclass", "ptr "+d, "ptr "+descName(b.Decl))
		c := f.tmp()
		f.emit("%s = icmp ne i32 %s, 0", c, r)
		f.emit("br i1 %s, label %%%s, label %%%s", c, hit, miss)
		f.start(hit)
		bound := f.coerce(obj, semant.Object, b.Decl)
		slot := f.alloca(repr(b.Decl))
		f.emit("store %s %s, ptr %s", bound.ty, bound.op, slot)
		saved := f.vars
		f.vars = &local{name: b.Name, ptr: slot, typ: b.Decl, next: f.vars}
		v := f.coerce(f.expr(b.Body), b.Body.Type(), e.Type())
		f.vars = saved
		phis = append(phis, fmt.Sprintf("[ %s, %%%s ]", v.op, f.block))
		f.emit("br label %%%s", end)
		f.start(miss)
	}
	f.emit("call void @cool_case_nomatch(ptr %s, ptr %s)", f.g.cstr(loc(e.Pos)), obj.op)
	f.emit("unreachable")
	f.start(end)
	t := f.tmp()
	f.emit("%s = phi %s %s", t, resTy, strings.Join(phis, ", "))
	return value{t, resTy}
}
