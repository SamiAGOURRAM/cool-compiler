// Package ast defines the syntax tree of a Cool program.
//
// The type checker fills in the static type of each expression (Expr.Type),
// and the code generator reads it.
package ast

// Pos is a position in a source file.
type Pos struct {
	File string
	Line int
}

// Program is a whole program: the classes of every source file.
type Program struct {
	Classes []*Class
}

type Class struct {
	Pos
	Name     string
	Parent   string // "Object" when the source gives no parent
	Features []Feature
}

// Feature is an *Attribute or a *Method.
type Feature interface{ feature() }

type Attribute struct {
	Pos
	Name string
	Type string
	Init Expr // nil when there is no initializer
}

type Method struct {
	Pos
	Name    string
	Formals []*Formal
	Return  string
	Body    Expr
}

type Formal struct {
	Pos
	Name string
	Type string
}

func (*Attribute) feature() {}
func (*Method) feature()    {}

// Expr is an expression. Type is its static type, set by the type checker.
type Expr interface {
	At() Pos
	Type() string
	SetType(string)
}

// Node holds what every expression has: a position and a static type.
type Node struct {
	Pos
	typ string
}

func (e *Node) At() Pos          { return e.Pos }
func (e *Node) Type() string     { return e.typ }
func (e *Node) SetType(t string) { e.typ = t }

type (
	IntConst struct {
		Node
		Value int32
	}
	StringConst struct {
		Node
		Value string
	}
	BoolConst struct {
		Node
		Value bool
	}
	// Object is a use of a name: a local, a formal, an attribute or self.
	Object struct {
		Node
		Name string
	}
	Assign struct {
		Node
		Name  string
		Value Expr
	}
	// Dispatch is recv.method(args), or method(args) on self when Recv is
	// nil. StaticType is set for recv@T.method(args).
	Dispatch struct {
		Node
		Recv       Expr
		StaticType string
		Method     string
		Args       []Expr
	}
	If struct {
		Node
		Cond, Then, Else Expr
	}
	While struct {
		Node
		Cond, Body Expr
	}
	Block struct {
		Node
		Exprs []Expr
	}
	// Let binds one name; the parser nests a let with several bindings.
	Let struct {
		Node
		Name string
		Decl string
		Init Expr // nil when there is no initializer
		Body Expr
	}
	Case struct {
		Node
		Expr     Expr
		Branches []*Branch
	}
	New struct {
		Node
		Class string
	}
	IsVoid struct {
		Node
		Expr Expr
	}
	// Binary is +, -, *, /, <, <= or =.
	Binary struct {
		Node
		Op          string
		Left, Right Expr
	}
	// Unary is ~ (integer negation) or not.
	Unary struct {
		Node
		Op   string
		Expr Expr
	}

	// Array extension: new Array[T](size), a[i], a[i] <- v.
	NewArray struct {
		Node
		Elem string // element type
		Size Expr
	}
	Index struct {
		Node
		Array, Index Expr
	}
	IndexAssign struct {
		Node
		Array, Index, Value Expr
	}
)

type Branch struct {
	Pos
	Name string
	Decl string
	Body Expr
}

// ArrayType returns the name of the array type with elements of type elem.
func ArrayType(elem string) string { return "Array[" + elem + "]" }

// ElemType returns the element type of an array type name, or "" when t is
// not an array type.
func ElemType(t string) string {
	if len(t) > 7 && t[:6] == "Array[" && t[len(t)-1] == ']' {
		return t[6 : len(t)-1]
	}
	return ""
}
