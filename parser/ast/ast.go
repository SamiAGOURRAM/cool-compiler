package ast

import (
	"compilerProject/lexer"
	"fmt"
)

// Node interface
type Node interface {
	TokenLiteral() string
}

// Statement interface
type Statement interface {
	Node
	statementNode()
}

// Expression interface
type Expression interface {
	Node
	expressionNode()
}

// define String method for ast expressions
func String(e Expression) string {
	return e.TokenLiteral()
}

// Feature interface
type Feature interface {
	Node
	featureNode()
	Expression
}

// TypeIdentifier represents a type identifier
type TypeIdentifier struct {
	Token lexer.Token
	Value string
}

type InfixExpression struct {
    Token    lexer.Token // The operator token (e.g., '+', '-', '*', etc.)
    Operator string
    Left     Expression
    Right    Expression
}

func (ie *InfixExpression) expressionNode()      {}
func (ie *InfixExpression) TokenLiteral() string { return ie.Token.Literal }

func (ti *TypeIdentifier) TokenLiteral() string { return ti.Token.Literal }
func (ti *TypeIdentifier) expressionNode()      {}

// ObjectIdentifier represents an object identifier
type ObjectIdentifier struct {
	Token lexer.Token
	Value string
}

func (oi *ObjectIdentifier) TokenLiteral() string { return oi.Token.Literal }
func (oi *ObjectIdentifier) expressionNode()      {}

// Program represents the entire program
type Program struct {
	Token  lexer.Token         // The first token of the program
	Classes []*Class
}

func (p *Program) TokenLiteral() string { return "" }
func (p *Program) expressionNode()  {  }


// Class represents a class definition
type Class struct {
	Token    lexer.Token
	Name     *TypeIdentifier
	Parent *TypeIdentifier // Optional inheritance
	Features []Feature
}

func (c *Class) TokenLiteral() string { return c.Token.Literal }

func (c *Class) expressionNode()  { }

// Attribute represents an attribute declaration
type Attribute struct {
	Token lexer.Token
	Name  *ObjectIdentifier
	Type  *TypeIdentifier
	Init  Expression // Optional initialization expression
}

func (a *Attribute) TokenLiteral() string { return a.Token.Literal }
func (a *Attribute) featureNode()         {}
func (a *Attribute) expressionNode()         {}

// Method represents a method declaration
type Method struct {
	Name     *ObjectIdentifier
	Formals  []*Formal
	Return   *TypeIdentifier
	BodyExpr Expression
}

func (m *Method) TokenLiteral() string { return m.Name.Value }
func (m *Method) expressionNode()         {}
func (m *Method) featureNode()         {}



// Formal represents a formal parameter in a method
type Formal struct {
	Token lexer.Token
	Name  *ObjectIdentifier
	Type  *TypeIdentifier
}

func (f *Formal) TokenLiteral() string { return f.Token.Literal }
func (f *Formal) expressionNode()  { }


// IfExpression represents an if-then-else expression
type IfExpression struct {
	Token       lexer.Token
	Condition   Expression
	Consequence Expression
	Alternative Expression
}

func (ie *IfExpression) TokenLiteral() string { return ie.Token.Literal }
func (ie *IfExpression) expressionNode()      {}

// WhileExpression represents a while loop
type WhileExpression struct {
	Token     lexer.Token
	Condition Expression
	Body      Expression
}

func (we *WhileExpression) TokenLiteral() string { return we.Token.Literal }
func (we *WhileExpression) expressionNode()      {}

// LetExpression represents a let-in expression
type LetExpression struct {
	Token    lexer.Token
	Bindings []*Binding
	In       Expression
}

func (le *LetExpression) TokenLiteral() string { return le.Token.Literal }
func (le *LetExpression) expressionNode()      {}

// Binding represents a binding in a let expression
type Binding struct {
	Token lexer.Token
	Name  *ObjectIdentifier
	Type  Type_
	Init  Expression // Optional initialization
}

func (b *Binding) TokenLiteral() string { return b.Token.Literal }
// Define a Type interface
type Type_ interface {
    Node
    typeNode()
	GetValue() string  // Add this method to the interface
}
// Implement the method for TypeIdentifier
func (ti *TypeIdentifier) GetValue() string {
    return ti.Value
}

// Implement the method for ArrayType
func (at *ArrayType) GetValue() string {
    return fmt.Sprintf("Array[%s]", at.ElementType.Value)
}
// Implement the Type interface for TypeIdentifier
func (ti *TypeIdentifier) typeNode() {}

// Implement the Type interface for ArrayType
func (at *ArrayType) typeNode() {}
type AssignExpr struct {
    Token    lexer.Token
    Name     *ObjectIdentifier   // Used for simple variable assignments (can be nil for array assignments)
    LeftExpr Expression         // Used for array element assignments (can be nil for simple variable assignments)
    Value    Expression
}

func (ae *AssignExpr) TokenLiteral() string { return ae.Token.Literal }
func (ae *AssignExpr) expressionNode()      {}

// CaseExpression represents a case expression
type CaseExpression struct {
	Token lexer.Token
	Expr  Expression
	Cases []*CaseBranch
}

func (ce *CaseExpression) TokenLiteral() string { return ce.Token.Literal }
func (ce *CaseExpression) expressionNode()      {}

// CaseBranch represents a branch in a case expression
type CaseBranch struct {
	Token lexer.Token
	Name  *ObjectIdentifier
	Type  *TypeIdentifier
	Expr  Expression
}

func (cb *CaseBranch) TokenLiteral() string { return cb.Token.Literal }

// NewExpression represents a "new TYPE" expression
type NewExpression struct {
	Token lexer.Token
	Type  *TypeIdentifier
}

func (ne *NewExpression) TokenLiteral() string { return ne.Token.Literal }
func (ne *NewExpression) expressionNode()      {}

// IsVoidExpression represents an "isvoid expr" expression
type IsVoidExpression struct {
	Token lexer.Token
	Expr  Expression
}

func (ive *IsVoidExpression) TokenLiteral() string { return ive.Token.Literal }
func (ive *IsVoidExpression) expressionNode()      {}


// UnaryExpression represents unary operations like ~, not
type UnaryExpression struct {
	Token    lexer.Token
	Operator string
	Expr     Expression
}

func (ue *UnaryExpression) TokenLiteral() string { return ue.Token.Literal }
func (ue *UnaryExpression) expressionNode()      {}

// IntegerLiteral represents an integer literal
type IntegerLiteral struct {
	Token lexer.Token
	Value int64
}

func (il *IntegerLiteral) TokenLiteral() string { return il.Token.Literal }
func (il *IntegerLiteral) expressionNode()      {}

// StringLiteral represents a string literal
type StringLiteral struct {
	Token lexer.Token
	Value string
}

func (sl *StringLiteral) TokenLiteral() string { return sl.Token.Literal }
func (sl *StringLiteral) expressionNode()      {}

// BooleanLiteral represents a boolean literal (true or false)
type BooleanLiteral struct {
	Token lexer.Token
	Value bool
}

func (bl *BooleanLiteral) TokenLiteral() string { return bl.Token.Literal }
func (bl *BooleanLiteral) expressionNode()      {}

type DynamicDispatch struct {
	Token     lexer.Token       // The token for the method name (e.g., '.')
	Receiver  Expression        // The object on which the method is called (e.g., 'x')
	Method    *ObjectIdentifier // The method being called
	Arguments []Expression      // List of arguments passed to the method
}

func (dd *DynamicDispatch) TokenLiteral() string { return dd.Token.Literal }
func (dd *DynamicDispatch) expressionNode()      {}

type StaticDispatch struct {
	Token     lexer.Token       // The token for the '@' symbol
	Receiver  Expression        // The object on which the method is called (e.g., 'x')
	Type      *TypeIdentifier   // The explicitly specified type
	Method    *ObjectIdentifier // The method being called
	Arguments []Expression      // List of arguments passed to the method
}

func (sd *StaticDispatch) TokenLiteral() string { return sd.Token.Literal }
func (sd *StaticDispatch) expressionNode()      {}

// Block represents a block of expressions { expr; expr; ... }
type Block struct {
	Token       lexer.Token
	Expressions []Expression
}

func (b *Block) TokenLiteral() string { return b.Token.Literal }
func (b *Block) expressionNode()      {}






// ArrayTypeNode represents an array type (e.g., "Array[Int]")
type ArrayType struct {
    Token      lexer.Token  // The "Array" token
    ElementType *TypeIdentifier
}

func (at *ArrayType) TokenLiteral() string {
    return at.Token.Literal
}
func (at *ArrayType) expressionNode() {}



// ArrayLiteral represents an array literal expression (e.g., "new Array[Int](size)")
type ArrayLiteral struct {
    Token      lexer.Token   // The "new" token
    Type       *ArrayType    // Array type
    Size       Expression    // Size expression
}

func (al *ArrayLiteral) expressionNode() {}
func (al *ArrayLiteral) TokenLiteral() string {
    return al.Token.Literal
}


// ArrayAccess represents an array access expression (e.g., "arr[index]")
type ArrayAccess struct {
    Token      lexer.Token   // The array identifier token
    Array      Expression    // The array expression
    Index      Expression    // The index expression
}

func (aa *ArrayAccess) expressionNode() {}
func (aa *ArrayAccess) TokenLiteral() string {
    return aa.Token.Literal
}
