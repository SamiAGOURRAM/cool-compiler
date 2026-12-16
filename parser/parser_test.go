package parser

import (
	"fmt"
	"strings"
	"testing"

	"github.com/SamiAGOURRAM/cool-compiler/ast"
)

// show prints an expression with every operator in parentheses.
func show(e ast.Expr) string {
	switch e := e.(type) {
	case *ast.IntConst:
		return fmt.Sprint(e.Value)
	case *ast.BoolConst:
		return fmt.Sprint(e.Value)
	case *ast.StringConst:
		return fmt.Sprintf("%q", e.Value)
	case *ast.Object:
		return e.Name
	case *ast.Assign:
		return "(" + e.Name + " <- " + show(e.Value) + ")"
	case *ast.Binary:
		return "(" + show(e.Left) + " " + e.Op + " " + show(e.Right) + ")"
	case *ast.Unary:
		return "(" + e.Op + " " + show(e.Expr) + ")"
	case *ast.IsVoid:
		return "(isvoid " + show(e.Expr) + ")"
	case *ast.Dispatch:
		var args []string
		for _, a := range e.Args {
			args = append(args, show(a))
		}
		recv := "self"
		if e.Recv != nil {
			recv = show(e.Recv)
		}
		if e.StaticType != "" {
			recv += "@" + e.StaticType
		}
		return recv + "." + e.Method + "(" + strings.Join(args, ", ") + ")"
	case *ast.Let:
		init := ""
		if e.Init != nil {
			init = " <- " + show(e.Init)
		}
		return "(let " + e.Name + " : " + e.Decl + init + " in " + show(e.Body) + ")"
	case *ast.If:
		return "(if " + show(e.Cond) + " then " + show(e.Then) + " else " + show(e.Else) + ")"
	case *ast.New:
		return "(new " + e.Class + ")"
	case *ast.NewArray:
		return "(new Array[" + e.Elem + "](" + show(e.Size) + "))"
	case *ast.Index:
		return show(e.Array) + "[" + show(e.Index) + "]"
	case *ast.IndexAssign:
		return "(" + show(e.Array) + "[" + show(e.Index) + "] <- " + show(e.Value) + ")"
	}
	return fmt.Sprintf("%T", e)
}

func parseExpr(t *testing.T, src string) string {
	t.Helper()
	classes, err := Parse("t.cl", "class Main { m() : Object { "+src+" }; };")
	if err != nil {
		t.Fatalf("%s: %v", src, err)
	}
	return show(classes[0].Features[0].(*ast.Method).Body)
}

// The cases follow the precedence table of section 11.1 of the Cool manual.
func TestPrecedence(t *testing.T) {
	cases := map[string]string{
		"1 + 2 * 3":                      "(1 + (2 * 3))",
		"1 - 2 - 3":                      "((1 - 2) - 3)",
		"8 / 4 / 2":                      "((8 / 4) / 2)",
		"~1 + 2":                         "((~ 1) + 2)",
		"~x.f()":                         "(~ x.f())",
		"isvoid x + 1":                   "((isvoid x) + 1)",
		"isvoid ~x":                      "(isvoid (~ x))",
		"not a = b":                      "(not (a = b))",
		"not a < b":                      "(not (a < b))",
		"a + 1 <= b * 2":                 "((a + 1) <= (b * 2))",
		"x <- y <- 1 + 2":                "(x <- (y <- (1 + 2)))",
		"x <- not y":                     "(x <- (not y))",
		"1 + let x : Int in x + 2":       "(1 + (let x : Int in (x + 2)))",
		"let a : Int <- 1, b : Int in a": "(let a : Int <- 1 in (let b : Int in a))",
		"x.f(1, 2).g()":                  "x.f(1, 2).g()",
		"x@A.f()":                        "x@A.f()",
		"f(x)":                           "self.f(x)",
		"if a then b else c fi + 1":      "((if a then b else c) + 1)",
		"a[i + 1] <- v":                  "(a[(i + 1)] <- v)",
		"a[1][2]":                        "a[1][2]",
		"new Array[Int](n * 2)":          "(new Array[Int]((n * 2)))",
		"a = not b":                      "(a = (not b))",
	}
	for src, want := range cases {
		if got := parseExpr(t, src); got != want {
			t.Errorf("%s\n got %s\nwant %s", src, got, want)
		}
	}
}

func TestSyntaxErrors(t *testing.T) {
	cases := map[string]string{
		"class Main { m() : Int { 1 < 2 < 3 }; };": "do not associate",
		"class Main { m() : Int { 1 + }; };":       "expected an expression",
		"class Main { m() : Int { { 1 } }; };":     "expected ';'",
		"class main {};":                           "expected type name",
		"class A { x : Int } ;":                    "expected ';'",
		"":                                         "at least one class",
		"class A { s : String <- \"abc\n};":        "unterminated string",
	}
	for src, want := range cases {
		_, err := Parse("t.cl", src)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: err = %v, want %q", src, err, want)
		}
	}
}

func TestClassStructure(t *testing.T) {
	classes, err := Parse("t.cl", `
class A inherits IO {
  x : Int <- 3;
  y : Array[Array[String]];
  f(a : Int, b : String) : SELF_TYPE { self };
};
class B {};`)
	if err != nil {
		t.Fatal(err)
	}
	a, b := classes[0], classes[1]
	if a.Name != "A" || a.Parent != "IO" || b.Parent != "Object" || len(a.Features) != 3 {
		t.Fatalf("classes: %+v %+v", a, b)
	}
	if y := a.Features[1].(*ast.Attribute); y.Type != "Array[Array[String]]" {
		t.Fatalf("array type: %q", y.Type)
	}
	f := a.Features[2].(*ast.Method)
	if f.Return != "SELF_TYPE" || len(f.Formals) != 2 || f.Formals[1].Type != "String" || f.Pos.Line != 5 {
		t.Fatalf("method: %+v", f)
	}
}
