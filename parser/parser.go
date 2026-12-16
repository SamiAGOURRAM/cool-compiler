// Package parser builds a syntax tree from Cool tokens (section 11 of the
// Cool manual). It is a recursive-descent parser with one function per
// precedence level, from lowest to highest:
//
//	<-  (right)       parsePrimary: ID <- expr, a[i] <- expr
//	not               parseNot
//	<= < =  (none)    parseCompare
//	+ -               parseAdd
//	* /               parseMul
//	isvoid            parseIsVoid
//	~                 parseNeg
//	@ . [ ]           parsePostfix
//
// let, assignment and not extend as far to the right as possible.
package parser

import (
	"fmt"

	"github.com/SamiAGOURRAM/cool-compiler/ast"
	"github.com/SamiAGOURRAM/cool-compiler/lexer"
)

// Error is a syntax error.
type Error struct {
	Pos ast.Pos
	Msg string
}

func (e *Error) Error() string { return fmt.Sprintf("%s:%d: %s", e.Pos.File, e.Pos.Line, e.Msg) }

// bailout stops parsing at the first syntax error.
type bailout struct{ err *Error }

type parser struct {
	file string
	toks []lexer.Token
	pos  int
}

// Parse parses one source file. It returns the classes, or the first
// lexical or syntax error.
func Parse(file, src string) (classes []*ast.Class, err error) {
	p := &parser{file: file, toks: lexer.All(src)}
	defer func() {
		if r := recover(); r != nil {
			b, ok := r.(bailout)
			if !ok {
				panic(r)
			}
			classes, err = nil, b.err
		}
	}()
	for _, t := range p.toks {
		if t.Kind == lexer.Error {
			p.failAt(t.Line, t.Text)
		}
	}
	for p.cur().Kind != lexer.EOF {
		classes = append(classes, p.parseClass())
		p.expect(lexer.Semi)
	}
	if len(classes) == 0 {
		p.fail("a program needs at least one class")
	}
	return classes, nil
}

func (p *parser) cur() lexer.Token  { return p.toks[p.pos] }
func (p *parser) next() lexer.Token { return p.toks[min(p.pos+1, len(p.toks)-1)] }
func (p *parser) at() ast.Pos       { return ast.Pos{File: p.file, Line: p.cur().Line} }
func (p *parser) is(k lexer.Kind) bool {
	return p.cur().Kind == k
}

func (p *parser) advance() lexer.Token {
	t := p.cur()
	if p.pos < len(p.toks)-1 {
		p.pos++
	}
	return t
}

func (p *parser) failAt(line int, format string, args ...any) {
	panic(bailout{&Error{Pos: ast.Pos{File: p.file, Line: line}, Msg: fmt.Sprintf(format, args...)}})
}

func (p *parser) fail(format string, args ...any) { p.failAt(p.cur().Line, format, args...) }

func (p *parser) describe(t lexer.Token) string {
	switch t.Kind {
	case lexer.TypeID, lexer.ObjectID:
		return fmt.Sprintf("%s %q", t.Kind, t.Text)
	case lexer.IntConst:
		return fmt.Sprintf("integer %d", t.Int)
	}
	return t.Kind.String()
}

func (p *parser) expect(k lexer.Kind) lexer.Token {
	if !p.is(k) {
		p.fail("syntax error: expected %s, found %s", k, p.describe(p.cur()))
	}
	return p.advance()
}

func (p *parser) parseClass() *ast.Class {
	pos := p.at()
	p.expect(lexer.Class)
	c := &ast.Class{Pos: pos, Name: p.expect(lexer.TypeID).Text, Parent: "Object"}
	if p.is(lexer.Inherits) {
		p.advance()
		c.Parent = p.expect(lexer.TypeID).Text
	}
	p.expect(lexer.LBrace)
	for !p.is(lexer.RBrace) {
		c.Features = append(c.Features, p.parseFeature())
		p.expect(lexer.Semi)
	}
	p.advance()
	return c
}

func (p *parser) parseFeature() ast.Feature {
	pos := p.at()
	name := p.expect(lexer.ObjectID).Text
	if p.is(lexer.LParen) {
		p.advance()
		m := &ast.Method{Pos: pos, Name: name}
		for !p.is(lexer.RParen) {
			if len(m.Formals) > 0 {
				p.expect(lexer.Comma)
			}
			fpos := p.at()
			fname := p.expect(lexer.ObjectID).Text
			p.expect(lexer.Colon)
			m.Formals = append(m.Formals, &ast.Formal{Pos: fpos, Name: fname, Type: p.parseType()})
		}
		p.advance()
		p.expect(lexer.Colon)
		m.Return = p.parseType()
		p.expect(lexer.LBrace)
		m.Body = p.parseExpr()
		p.expect(lexer.RBrace)
		return m
	}
	p.expect(lexer.Colon)
	a := &ast.Attribute{Pos: pos, Name: name, Type: p.parseType()}
	if p.is(lexer.Assign) {
		p.advance()
		a.Init = p.parseExpr()
	}
	return a
}

// parseType reads a type name: TYPE, or Array[type] (array extension).
func (p *parser) parseType() string {
	name := p.expect(lexer.TypeID).Text
	if name == "Array" && p.is(lexer.LBracket) {
		p.advance()
		elem := p.parseType()
		p.expect(lexer.RBracket)
		return ast.ArrayType(elem)
	}
	return name
}

func (p *parser) parseExpr() ast.Expr { return p.parseNot() }

func (p *parser) parseNot() ast.Expr {
	if p.is(lexer.Not) {
		pos := p.at()
		p.advance()
		return &ast.Unary{Node: ast.Node{Pos: pos}, Op: "not", Expr: p.parseNot()}
	}
	return p.parseCompare()
}

func compareOp(k lexer.Kind) string {
	switch k {
	case lexer.Less:
		return "<"
	case lexer.LessEq:
		return "<="
	case lexer.Equal:
		return "="
	}
	return ""
}

// Comparisons do not associate: a < b < c is a syntax error.
func (p *parser) parseCompare() ast.Expr {
	left := p.parseAdd()
	op := compareOp(p.cur().Kind)
	if op == "" {
		return left
	}
	pos := p.at()
	p.advance()
	e := &ast.Binary{Node: ast.Node{Pos: pos}, Op: op, Left: left, Right: p.parseAdd()}
	if compareOp(p.cur().Kind) != "" {
		p.fail("syntax error: comparison operators do not associate; use parentheses")
	}
	return e
}

func (p *parser) parseAdd() ast.Expr {
	e := p.parseMul()
	for p.is(lexer.Plus) || p.is(lexer.Minus) {
		pos, op := p.at(), "+"
		if p.advance().Kind == lexer.Minus {
			op = "-"
		}
		e = &ast.Binary{Node: ast.Node{Pos: pos}, Op: op, Left: e, Right: p.parseMul()}
	}
	return e
}

func (p *parser) parseMul() ast.Expr {
	e := p.parseIsVoid()
	for p.is(lexer.Star) || p.is(lexer.Slash) {
		pos, op := p.at(), "*"
		if p.advance().Kind == lexer.Slash {
			op = "/"
		}
		e = &ast.Binary{Node: ast.Node{Pos: pos}, Op: op, Left: e, Right: p.parseIsVoid()}
	}
	return e
}

func (p *parser) parseIsVoid() ast.Expr {
	if p.is(lexer.IsVoid) {
		pos := p.at()
		p.advance()
		return &ast.IsVoid{Node: ast.Node{Pos: pos}, Expr: p.parseIsVoid()}
	}
	return p.parseNeg()
}

func (p *parser) parseNeg() ast.Expr {
	if p.is(lexer.Tilde) {
		pos := p.at()
		p.advance()
		return &ast.Unary{Node: ast.Node{Pos: pos}, Op: "~", Expr: p.parseNeg()}
	}
	return p.parsePostfix()
}

func (p *parser) parsePostfix() ast.Expr {
	e := p.parsePrimary()
	for {
		pos := p.at()
		switch {
		case p.is(lexer.Dot):
			p.advance()
			name := p.expect(lexer.ObjectID).Text
			e = &ast.Dispatch{Node: ast.Node{Pos: pos}, Recv: e, Method: name, Args: p.parseArgs()}
		case p.is(lexer.At):
			p.advance()
			typ := p.expect(lexer.TypeID).Text
			p.expect(lexer.Dot)
			name := p.expect(lexer.ObjectID).Text
			e = &ast.Dispatch{Node: ast.Node{Pos: pos}, Recv: e, StaticType: typ, Method: name, Args: p.parseArgs()}
		case p.is(lexer.LBracket):
			p.advance()
			idx := p.parseExpr()
			p.expect(lexer.RBracket)
			if p.is(lexer.Assign) {
				p.advance()
				return &ast.IndexAssign{Node: ast.Node{Pos: pos}, Array: e, Index: idx, Value: p.parseExpr()}
			}
			e = &ast.Index{Node: ast.Node{Pos: pos}, Array: e, Index: idx}
		default:
			return e
		}
	}
}

func (p *parser) parseArgs() []ast.Expr {
	p.expect(lexer.LParen)
	args := []ast.Expr{}
	for !p.is(lexer.RParen) {
		if len(args) > 0 {
			p.expect(lexer.Comma)
		}
		args = append(args, p.parseExpr())
	}
	p.advance()
	return args
}

func (p *parser) parsePrimary() ast.Expr {
	pos := p.at()
	node := ast.Node{Pos: pos}
	t := p.cur()
	switch t.Kind {
	case lexer.ObjectID:
		p.advance()
		switch {
		case p.is(lexer.Assign):
			p.advance()
			return &ast.Assign{Node: node, Name: t.Text, Value: p.parseExpr()}
		case p.is(lexer.LParen):
			return &ast.Dispatch{Node: node, Method: t.Text, Args: p.parseArgs()}
		}
		return &ast.Object{Node: node, Name: t.Text}
	case lexer.IntConst:
		p.advance()
		return &ast.IntConst{Node: node, Value: t.Int}
	case lexer.StrConst:
		p.advance()
		return &ast.StringConst{Node: node, Value: t.Text}
	case lexer.BoolConst:
		p.advance()
		return &ast.BoolConst{Node: node, Value: t.Bool}
	case lexer.LParen:
		p.advance()
		e := p.parseExpr()
		p.expect(lexer.RParen)
		return e
	case lexer.LBrace:
		p.advance()
		b := &ast.Block{Node: node}
		for {
			b.Exprs = append(b.Exprs, p.parseExpr())
			p.expect(lexer.Semi)
			if p.is(lexer.RBrace) {
				p.advance()
				return b
			}
		}
	case lexer.If:
		p.advance()
		e := &ast.If{Node: node, Cond: p.parseExpr()}
		p.expect(lexer.Then)
		e.Then = p.parseExpr()
		p.expect(lexer.Else)
		e.Else = p.parseExpr()
		p.expect(lexer.Fi)
		return e
	case lexer.While:
		p.advance()
		e := &ast.While{Node: node, Cond: p.parseExpr()}
		p.expect(lexer.Loop)
		e.Body = p.parseExpr()
		p.expect(lexer.Pool)
		return e
	case lexer.Let:
		p.advance()
		return p.parseLetBindings()
	case lexer.Case:
		p.advance()
		e := &ast.Case{Node: node, Expr: p.parseExpr()}
		p.expect(lexer.Of)
		for {
			bpos := p.at()
			name := p.expect(lexer.ObjectID).Text
			p.expect(lexer.Colon)
			decl := p.expect(lexer.TypeID).Text
			p.expect(lexer.Arrow)
			e.Branches = append(e.Branches, &ast.Branch{Pos: bpos, Name: name, Decl: decl, Body: p.parseExpr()})
			p.expect(lexer.Semi)
			if p.is(lexer.Esac) {
				p.advance()
				return e
			}
		}
	case lexer.New:
		p.advance()
		name := p.expect(lexer.TypeID).Text
		if name == "Array" && p.is(lexer.LBracket) {
			p.advance()
			elem := p.parseType()
			p.expect(lexer.RBracket)
			p.expect(lexer.LParen)
			size := p.parseExpr()
			p.expect(lexer.RParen)
			return &ast.NewArray{Node: node, Elem: elem, Size: size}
		}
		return &ast.New{Node: node, Class: name}
	case lexer.Not, lexer.IsVoid, lexer.Tilde:
		// A prefix operator in operand position, as in 1 + ~x or x = not y.
		return p.parseNot()
	}
	p.fail("syntax error: expected an expression, found %s", p.describe(t))
	return nil
}

// parseLetBindings parses "x : T [<- e], ... in body" after "let".
// A let with several bindings becomes nested lets.
func (p *parser) parseLetBindings() ast.Expr {
	pos := p.at()
	e := &ast.Let{Node: ast.Node{Pos: pos}, Name: p.expect(lexer.ObjectID).Text}
	p.expect(lexer.Colon)
	e.Decl = p.parseType()
	if p.is(lexer.Assign) {
		p.advance()
		e.Init = p.parseExpr()
	}
	if p.is(lexer.Comma) {
		p.advance()
		e.Body = p.parseLetBindings()
		return e
	}
	p.expect(lexer.In)
	e.Body = p.parseExpr()
	return e
}
