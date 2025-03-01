package parser_test

import (
    "strings"
    "testing"
	"fmt"
    "compilerProject/lexer"
    "compilerProject/parser"
	"compilerProject/parser/ast"
	// "reflect"

)

// // Helper function to check parser errors
func checkParserErrors(t *testing.T, p *parser.Parser) {
    errors := p.Errors()
    if len(errors) > 0 {
        t.Errorf("parser has %d errors", len(errors))
        for _, msg := range errors {
            t.Errorf("parser error: %q", msg)
        }
        t.FailNow()
    }
}

// Test parseIntegerLiteral
func TestParseIntegerLiteral(t *testing.T) {
    input := "42"

    l := lexer.NewLexer(strings.NewReader(input))
    p := parser.New(l)

    expr := p.ParseExpression(parser.LOWEST)
    checkParserErrors(t, p)

    intLit, ok := expr.(*ast.IntegerLiteral)
    if !ok {
        t.Fatalf("expression is not an IntegerLiteral. got=%T", expr)
    }

    if intLit.Value != 42 {
        t.Errorf("intLit.Value is not 42. got=%d", intLit.Value)
    }

    if intLit.Token.Literal != "42" {
        t.Errorf("intLit.Token.Literal not '42'. got=%s", intLit.Token.Literal)
    }
}

// Test parseStringLiteral
func TestParseStringLiteral(t *testing.T) {
    input := `"hello"`

    l := lexer.NewLexer(strings.NewReader(input))
    p := parser.New(l)

    expr := p.ParseExpression(parser.LOWEST)
    checkParserErrors(t, p)

    strLit, ok := expr.(*ast.StringLiteral)
    if !ok {
        t.Fatalf("expression is not a StringLiteral. got=%T", expr)
    }

    if strLit.Value != "hello" {
        t.Errorf("strLit.Value is not 'hello'. got=%s", strLit.Value)
    }

    // Expect the Token.Literal to be the unquoted string
    if strLit.Token.Literal != "hello" {
        t.Errorf("strLit.Token.Literal not 'hello'. got=%s", strLit.Token.Literal)
    }
}
// Test parseBooleanLiteral
func TestParseBooleanLiteral(t *testing.T) {
    tests := []struct {
        input    string
        expected bool
    }{
        {"true", true},
        {"false", false},
    }

    for _, tt := range tests {
        l := lexer.NewLexer(strings.NewReader(tt.input))
        p := parser.New(l)

        expr := p.ParseExpression(parser.LOWEST)
        checkParserErrors(t, p)

        boolLit, ok := expr.(*ast.BooleanLiteral)
        if !ok {
            t.Fatalf("expression is not a BooleanLiteral. got=%T", expr)
        }

        if boolLit.Value != tt.expected {
            t.Errorf("boolLit.Value is not %t. got=%t", tt.expected, boolLit.Value)
        }

        if boolLit.Token.Literal != tt.input {
            t.Errorf("boolLit.Token.Literal not '%s'. got=%s", tt.input, boolLit.Token.Literal)
        }
    }
}

// Test parseIdentifier
func TestParseIdentifier(t *testing.T) {
    input := "myVariable"

    l := lexer.NewLexer(strings.NewReader(input))
    p := parser.New(l)

    expr := p.ParseExpression(parser.LOWEST)
    checkParserErrors(t, p)

    ident, ok := expr.(*ast.ObjectIdentifier)
    if !ok {
        t.Fatalf("expression is not an ObjectIdentifier. got=%T", expr)
    }

    if ident.Value != "myVariable" {
        t.Errorf("ident.Value is not 'myVariable'. got=%s", ident.Value)
    }

    if ident.Token.Literal != "myVariable" {
        t.Errorf("ident.Token.Literal not 'myVariable'. got=%s", ident.Token.Literal)
    }
}

// Test parseTypeIdentifier
func TestParseTypeIdentifier(t *testing.T) {
    input := "MyType"

    l := lexer.NewLexer(strings.NewReader(input))
    p := parser.New(l)

    expr := p.ParseExpression(parser.LOWEST)
    checkParserErrors(t, p)

    typeIdent, ok := expr.(*ast.TypeIdentifier)
    if !ok {
        t.Fatalf("expression is not a TypeIdentifier. got=%T", expr)
    }

    if typeIdent.Value != "MyType" {
        t.Errorf("typeIdent.Value is not 'MyType'. got=%s", typeIdent.Value)
    }

    if typeIdent.Token.Literal != "MyType" {
        t.Errorf("typeIdent.Token.Literal not 'MyType'. got=%s", typeIdent.Token.Literal)
    }
}

func TestParseAttribute(t *testing.T) {
    tests := []struct {
        input    string
        expected *ast.Attribute
    }{
        {
            input: "attr1 : Int <- 42;",
            expected: &ast.Attribute{
                Name: &ast.ObjectIdentifier{Value: "attr1"},
                Type: &ast.TypeIdentifier{Value: "Int"},
                Init: &ast.IntegerLiteral{Value: 42},
            },
        },
        {
            input: "attr1 : Int;",
            expected: &ast.Attribute{
                Name: &ast.ObjectIdentifier{Value: "attr1"},
                Type: &ast.TypeIdentifier{Value: "Int"},
                Init: nil,
            },
        },
        {
            input: "attr2 : Bool <- false;",
            expected: &ast.Attribute{
                Name: &ast.ObjectIdentifier{Value: "attr2"},
                Type: &ast.TypeIdentifier{Value: "Bool"},
                Init: &ast.BooleanLiteral{Value: false},
            },
        },
        {
            input: "attr_string : String;",
            expected: &ast.Attribute{
                Name: &ast.ObjectIdentifier{Value: "attr_string"},
                Type: &ast.TypeIdentifier{Value: "String"},
                Init: nil,
            },
        },
        {
            input: "attr_string : String <- \"hello\";",
            expected: &ast.Attribute{
                Name: &ast.ObjectIdentifier{Value: "attr_string"},
                Type: &ast.TypeIdentifier{Value: "String"},
                Init: &ast.StringLiteral{Value: "hello"},
            },
        },
    }

    for _, tt := range tests {
        alpha := lexer.NewLexer(strings.NewReader(tt.input))
        p := parser.New(alpha)
        fmt.Printf("Testing input: %q\n", tt.input)
        feature := p.ParseAttribute()

        // Log parser errors
        errors := p.Errors()
        if len(errors) > 0 {
            t.Errorf("Parser has %d errors:", len(errors))
            for _, msg := range errors {
                t.Errorf("Parser error: %q", msg)
            }
            t.FailNow()
        }

        // Perform type assertion
        attr, ok := feature.(*ast.Attribute)
        if !ok {
            t.Fatalf("Parsed feature is not an Attribute. got=%T", feature)
        }

        // Validate Name
        if attr.Name.Value != tt.expected.Name.Value {
            t.Errorf("Attribute name is not %s. got=%s", tt.expected.Name.Value, attr.Name.Value)
        }

        // Validate Type
        if attr.Type.Value != tt.expected.Type.Value {
            t.Errorf("Attribute type is not %s. got=%s", tt.expected.Type.Value, attr.Type.Value)
        }

        // Validate Init
        if tt.expected.Init == nil && attr.Init != nil {
            t.Errorf("Expected no initialization expression, but got one")
        } else if tt.expected.Init != nil {
            switch expectedInit := tt.expected.Init.(type) {
            case *ast.IntegerLiteral:
                intLit, ok := attr.Init.(*ast.IntegerLiteral)
                if !ok {
                    t.Fatalf("Initialization expression is not an IntegerLiteral. got=%T", attr.Init)
                }
                if intLit.Value != expectedInit.Value {
                    t.Errorf("Initialization value is not %d. got=%d", expectedInit.Value, intLit.Value)
                }
            case *ast.BooleanLiteral:
                boolLit, ok := attr.Init.(*ast.BooleanLiteral)
                if !ok {
                    t.Fatalf("Initialization expression is not a BooleanLiteral. got=%T", attr.Init)
                }
                if boolLit.Value != expectedInit.Value {
                    t.Errorf("Initialization value is not %v. got=%v", expectedInit.Value, boolLit.Value)
                }
            case *ast.StringLiteral:
                strLit, ok := attr.Init.(*ast.StringLiteral)
                if !ok {
                    t.Fatalf("Initialization expression is not a StringLiteral. got=%T", attr.Init)
                }
                if strLit.Value != expectedInit.Value {
                    t.Errorf("Initialization value is not %q. got=%q", expectedInit.Value, strLit.Value)
                }
            default:
                t.Fatalf("Unexpected type for initialization expression: %T", tt.expected.Init)
            }
        }
    }
}


func TestParseExpression(t *testing.T) {
    tests := []struct {
        input    string
        expected ast.Expression
    }{
        {
            input: "x",
            expected: &ast.ObjectIdentifier{
                Token: lexer.Token{Type: lexer.OBJECTID, Literal: "x"},
                Value: "x",
            },
        },
        {
            input: "42",
            expected: &ast.IntegerLiteral{
                Token: lexer.Token{Type: lexer.INT_CONST, Literal: "42"},
                Value: 42,
            },
        },
        {
            input: "\"hello\"",
            expected: &ast.StringLiteral{
                Token: lexer.Token{Type: lexer.STR_CONST, Literal: "hello"},
                Value: "hello",
            },
        },
        {
            input: "true",
            expected: &ast.BooleanLiteral{
                Token: lexer.Token{Type: lexer.BOOL_CONST, Literal: "true"},
                Value: true,
            },
        },
        {
            input: "x <- 42",
            expected: &ast.AssignExpr{
                Token: lexer.Token{Type: lexer.ASSIGN, Literal: "<-"},
                Name: &ast.ObjectIdentifier{
                    Token: lexer.Token{Type: lexer.OBJECTID, Literal: "x"},
                    Value: "x",
                },
                Value: &ast.IntegerLiteral{
                    Token: lexer.Token{Type: lexer.INT_CONST, Literal: "42"},
                    Value: 42,
                },
            },
        },
        {
            input: "x.f(x, y)",
            expected: &ast.DynamicDispatch{
                Token: lexer.Token{Type: lexer.DOT, Literal: "."},
                Receiver: &ast.ObjectIdentifier{
                    Token: lexer.Token{Type: lexer.OBJECTID, Literal: "x"},
                    Value: "x",
                },
                Method: &ast.ObjectIdentifier{
                    Token: lexer.Token{Type: lexer.OBJECTID, Literal: "f"},
                    Value: "f",
                },
                Arguments: []ast.Expression{},
            },
        },
        {
            input: "if x then y else z fi",
            expected: &ast.IfExpression{
                Token: lexer.Token{Type: lexer.IF, Literal: "if"},
                Condition: &ast.ObjectIdentifier{
                    Token: lexer.Token{Type: lexer.OBJECTID, Literal: "x"},
                    Value: "x",
                },
                Consequence: &ast.ObjectIdentifier{
                    Token: lexer.Token{Type: lexer.OBJECTID, Literal: "y"},
                    Value: "y",
                },
                Alternative: &ast.ObjectIdentifier{
                    Token: lexer.Token{Type: lexer.OBJECTID, Literal: "z"},
                    Value: "z",
                },
            },
        },
        {
            input: "while x loop y pool",
            expected: &ast.WhileExpression{
                Token: lexer.Token{Type: lexer.WHILE, Literal: "while"},
                Condition: &ast.ObjectIdentifier{
                    Token: lexer.Token{Type: lexer.OBJECTID, Literal: "x"},
                    Value: "x",
                },
                Body: &ast.ObjectIdentifier{
                    Token: lexer.Token{Type: lexer.OBJECTID, Literal: "y"},
                    Value: "y",
                },
            },
        },
        {
            input: "{ x; y }",
            expected: &ast.Block{
                Token: lexer.Token{Type: lexer.LBRACE, Literal: "{"},
                Expressions: []ast.Expression{
                    &ast.ObjectIdentifier{
                        Token: lexer.Token{Type: lexer.OBJECTID, Literal: "x"},
                        Value: "x",
                    },
                    &ast.ObjectIdentifier{
                        Token: lexer.Token{Type: lexer.OBJECTID, Literal: "y"},
                        Value: "y",
                    },
                },
            },
        },
        {
            input: "let x : Int in y",
            expected: &ast.LetExpression{
                Token: lexer.Token{Type: lexer.LET, Literal: "let"},
                Bindings: []*ast.Binding{
                    {
                        Token: lexer.Token{Type: lexer.OBJECTID, Literal: "x"},
                        Name: &ast.ObjectIdentifier{
                            Token: lexer.Token{Type: lexer.OBJECTID, Literal: "x"},
                            Value: "x",
                        },
                        Type: &ast.TypeIdentifier{
                            Token: lexer.Token{Type: lexer.TYPEID, Literal: "Int"},
                            Value: "Int",
                        },
                    },
                },
                In: &ast.ObjectIdentifier{
                    Token: lexer.Token{Type: lexer.OBJECTID, Literal: "y"},
                    Value: "y",
                },
            },
        },
        {
            input: "case x of y : Int => z; esac",
            expected: &ast.CaseExpression{
                Token: lexer.Token{Type: lexer.CASE, Literal: "case"},
                Expr: &ast.ObjectIdentifier{
                    Token: lexer.Token{Type: lexer.OBJECTID, Literal: "x"},
                    Value: "x",
                },
                Cases: []*ast.CaseBranch{
                    {
                        Token: lexer.Token{Type: lexer.OBJECTID, Literal: "y"},
                        Name: &ast.ObjectIdentifier{
                            Token: lexer.Token{Type: lexer.OBJECTID, Literal: "y"},
                            Value: "y",
                        },
                        Type: &ast.TypeIdentifier{
                            Token: lexer.Token{Type: lexer.TYPEID, Literal: "Int"},
                            Value: "Int",
                        },
                        Expr: &ast.ObjectIdentifier{
                            Token: lexer.Token{Type: lexer.OBJECTID, Literal: "z"},
                            Value: "z",
                        },
                    },
                },
            },
        },
        {
            input: "new Int",
            expected: &ast.NewExpression{
                Token: lexer.Token{Type: lexer.NEW, Literal: "new"},
                Type: &ast.TypeIdentifier{
                    Token: lexer.Token{Type: lexer.TYPEID, Literal: "Int"},
                    Value: "Int",
                },
            },
        },
		{
			input: "isvoid x",
			expected: &ast.IsVoidExpression{
				Token: lexer.Token{Type: lexer.ISVOID, Literal: "isvoid"},
				Expr: &ast.ObjectIdentifier{
					Token: lexer.Token{Type: lexer.OBJECTID, Literal: "x"},
					Value: "x",
				},
			},
		},
		{
			input: "1 + 2",
			expected: &ast.InfixExpression{
				Token:    lexer.Token{Type: lexer.PLUS, Literal: "+"},
				Operator: "+",
				Left: &ast.IntegerLiteral{
					Token: lexer.Token{Type: lexer.INT_CONST, Literal: "1"},
					Value: 1,
				},
				Right: &ast.IntegerLiteral{
					Token: lexer.Token{Type: lexer.INT_CONST, Literal: "2"},
					Value: 2,
				},
			},
		},
		{
			input: "1 - 2",
			expected: &ast.InfixExpression{
				Token:    lexer.Token{Type: lexer.MINUS, Literal: "-"},
				Operator: "-",
				Left: &ast.IntegerLiteral{
					Token: lexer.Token{Type: lexer.INT_CONST, Literal: "1"},
					Value: 1,
				},
				Right: &ast.IntegerLiteral{
					Token: lexer.Token{Type: lexer.INT_CONST, Literal: "2"},
					Value: 2,
				},
			},
		},
		{
			input: "1 * 2",
			expected: &ast.InfixExpression{
				Token:    lexer.Token{Type: lexer.TIMES, Literal: "*"},
				Operator: "*",
				Left: &ast.IntegerLiteral{
					Token: lexer.Token{Type: lexer.INT_CONST, Literal: "1"},
					Value: 1,
				},
				Right: &ast.IntegerLiteral{
					Token: lexer.Token{Type: lexer.INT_CONST, Literal: "2"},
					Value: 2,
				},
			},
		},
		{
			input: "1 / 2",
			expected: &ast.InfixExpression{
				Token:    lexer.Token{Type: lexer.DIVIDE, Literal: "/"},
				Operator: "/",
				Left: &ast.IntegerLiteral{
					Token: lexer.Token{Type: lexer.INT_CONST, Literal: "1"},
					Value: 1,
				},
				Right: &ast.IntegerLiteral{
					Token: lexer.Token{Type: lexer.INT_CONST, Literal: "2"},
					Value: 2,
				},
			},
		},
		{
			input: "1 < 2",
			expected: &ast.InfixExpression{
				Token:    lexer.Token{Type: lexer.LT, Literal: "<"},
				Operator: "<",
				Left: &ast.IntegerLiteral{
					Token: lexer.Token{Type: lexer.INT_CONST, Literal: "1"},
					Value: 1,
				},
				Right: &ast.IntegerLiteral{
					Token: lexer.Token{Type: lexer.INT_CONST, Literal: "2"},
					Value: 2,
				},
			},
		},
		{
			input: "1 <= 2",
			expected: &ast.InfixExpression{
				Token:    lexer.Token{Type: lexer.LE, Literal: "<="},
				Operator: "<=",
				Left: &ast.IntegerLiteral{
					Token: lexer.Token{Type: lexer.INT_CONST, Literal: "1"},
					Value: 1,
				},
				Right: &ast.IntegerLiteral{
					Token: lexer.Token{Type: lexer.INT_CONST, Literal: "2"},
					Value: 2,
				},
			},
		},
		{
			input: "1 = 2",
			expected: &ast.InfixExpression{
				Token:    lexer.Token{Type: lexer.EQ, Literal: "="},
				Operator: "=",
				Left: &ast.IntegerLiteral{
					Token: lexer.Token{Type: lexer.INT_CONST, Literal: "1"},
					Value: 1,
				},
				Right: &ast.IntegerLiteral{
					Token: lexer.Token{Type: lexer.INT_CONST, Literal: "2"},
					Value: 2,
				},
			},
		},
		{
			input: "1 + 1 * 4",
			expected: &ast.InfixExpression{
				Token:    lexer.Token{Type: lexer.PLUS, Literal: "+"},
				Operator: "+",
				Left: &ast.IntegerLiteral{
					Token: lexer.Token{Type: lexer.INT_CONST, Literal: "1"},
					Value: 1,
				},
				Right: &ast.InfixExpression{
					Token:    lexer.Token{Type: lexer.TIMES, Literal: "*"},
					Operator: "*",
					Left: &ast.IntegerLiteral{
						Token: lexer.Token{Type: lexer.INT_CONST, Literal: "1"},
						Value: 1,
					},
					Right: &ast.IntegerLiteral{
						Token: lexer.Token{Type: lexer.INT_CONST, Literal: "4"},
						Value: 4,
					},
				},
			},
		},
		{
			input: "(1 + 3) / 4",
			expected: &ast.InfixExpression{
				Token:    lexer.Token{Type: lexer.DIVIDE, Literal: "/"},
				Operator: "/",
				Left: &ast.InfixExpression{
					Token:    lexer.Token{Type: lexer.PLUS, Literal: "+"},
					Operator: "+",
					Left: &ast.IntegerLiteral{
						Token: lexer.Token{Type: lexer.INT_CONST, Literal: "1"},
						Value: 1,
					},
					Right: &ast.IntegerLiteral{
						Token: lexer.Token{Type: lexer.INT_CONST, Literal: "3"},
						Value: 3,
					},
				},
				Right: &ast.IntegerLiteral{
					Token: lexer.Token{Type: lexer.INT_CONST, Literal: "4"},
					Value: 4,
				},
			},
		},
		{
			input: "1 + (3 / 4)",
			expected: &ast.InfixExpression{
				Token:    lexer.Token{Type: lexer.PLUS, Literal: "+"},
				Operator: "+",
				Left: &ast.IntegerLiteral{
					Token: lexer.Token{Type: lexer.INT_CONST, Literal: "1"},
					Value: 1,
				},
				Right: &ast.InfixExpression{
					Token:    lexer.Token{Type: lexer.DIVIDE, Literal: "/"},
					Operator: "/",
					Left: &ast.IntegerLiteral{
						Token: lexer.Token{Type: lexer.INT_CONST, Literal: "3"},
						Value: 3,
					},
					Right: &ast.IntegerLiteral{
						Token: lexer.Token{Type: lexer.INT_CONST, Literal: "4"},
						Value: 4,
					},
				},
			},
		},
		{
			input: "1 + 3 / 4",
			expected: &ast.InfixExpression{
				Token:    lexer.Token{Type: lexer.PLUS, Literal: "+"},
				Operator: "+",
				Left: &ast.IntegerLiteral{
					Token: lexer.Token{Type: lexer.INT_CONST, Literal: "1"},
					Value: 1,
				},
				Right: &ast.InfixExpression{
					Token:    lexer.Token{Type: lexer.DIVIDE, Literal: "/"},
					Operator: "/",
					Left: &ast.IntegerLiteral{
						Token: lexer.Token{Type: lexer.INT_CONST, Literal: "3"},
						Value: 3,
					},
					Right: &ast.IntegerLiteral{
						Token: lexer.Token{Type: lexer.INT_CONST, Literal: "4"},
						Value: 4,
					},
				},
			},
		},
		{
			input: "(1 + 3) * (4 - 2)",
			expected: &ast.InfixExpression{
				Token:    lexer.Token{Type: lexer.TIMES, Literal: "*"},
				Operator: "*",
				Left: &ast.InfixExpression{
					Token:    lexer.Token{Type: lexer.PLUS, Literal: "+"},
					Operator: "+",
					Left: &ast.IntegerLiteral{
						Token: lexer.Token{Type: lexer.INT_CONST, Literal: "1"},
						Value: 1,
					},
					Right: &ast.IntegerLiteral{
						Token: lexer.Token{Type: lexer.INT_CONST, Literal: "3"},
						Value: 3,
					},
				},
				Right: &ast.InfixExpression{
					Token:    lexer.Token{Type: lexer.MINUS, Literal: "-"},
					Operator: "-",
					Left: &ast.IntegerLiteral{
						Token: lexer.Token{Type: lexer.INT_CONST, Literal: "4"},
						Value: 4,
					},
					Right: &ast.IntegerLiteral{
						Token: lexer.Token{Type: lexer.INT_CONST, Literal: "2"},
						Value: 2,
					},
				},
			},
		},
		{
			input: "true | false",
			expected: &ast.InfixExpression{
				Token:    lexer.Token{Type: lexer.OR, Literal: "|"},
				Operator: "|",
				Left: &ast.BooleanLiteral{
					Token: lexer.Token{Type: lexer.BOOL_CONST, Literal: "true"},
					Value: true,
				},
				Right: &ast.BooleanLiteral{
					Token: lexer.Token{Type: lexer.BOOL_CONST, Literal: "false"},
					Value: false,
				},
			},
		},
		{
			input: "(1 = 1) | (2 < 3)",
			expected: &ast.InfixExpression{
				Token:    lexer.Token{Type: lexer.OR, Literal: "|"},
				Operator: "|",
				Left: &ast.InfixExpression{
					Token:    lexer.Token{Type: lexer.EQ, Literal: "="},
					Operator: "=",
					Left: &ast.IntegerLiteral{
						Token: lexer.Token{Type: lexer.INT_CONST, Literal: "1"},
						Value: 1,
					},
					Right: &ast.IntegerLiteral{
						Token: lexer.Token{Type: lexer.INT_CONST, Literal: "1"},
						Value: 1,
					},
				},
				Right: &ast.InfixExpression{
					Token:    lexer.Token{Type: lexer.LT, Literal: "<"},
					Operator: "<",
					Left: &ast.IntegerLiteral{
						Token: lexer.Token{Type: lexer.INT_CONST, Literal: "2"},
						Value: 2,
					},
					Right: &ast.IntegerLiteral{
						Token: lexer.Token{Type: lexer.INT_CONST, Literal: "3"},
						Value: 3,
					},
				},
			},
		},
		{
			input: "true & false | true",
			expected: &ast.InfixExpression{
				Token:    lexer.Token{Type: lexer.OR, Literal: "|"},
				Operator: "|",
				Left: &ast.InfixExpression{
					Token:    lexer.Token{Type: lexer.AND, Literal: "&"},
					Operator: "&",
					Left: &ast.BooleanLiteral{
						Token: lexer.Token{Type: lexer.BOOL_CONST, Literal: "true"},
						Value: true,
					},
					Right: &ast.BooleanLiteral{
						Token: lexer.Token{Type: lexer.BOOL_CONST, Literal: "false"},
						Value: false,
					},
				},
				Right: &ast.BooleanLiteral{
					Token: lexer.Token{Type: lexer.BOOL_CONST, Literal: "true"},
					Value: true,
				},
			},
		},
		{
			input: "x@Int.f(1, 2)",
			expected: &ast.StaticDispatch{
				Token: lexer.Token{Type: lexer.AT, Literal: "@"},
				Receiver: &ast.ObjectIdentifier{
					Token: lexer.Token{Type: lexer.OBJECTID, Literal: "x"},
					Value: "x",
				},
				Type: &ast.TypeIdentifier{
					Token: lexer.Token{Type: lexer.TYPEID, Literal: "Int"},
					Value: "Int",
				},
				Method: &ast.ObjectIdentifier{
					Token: lexer.Token{Type: lexer.OBJECTID, Literal: "f"},
					Value: "f",
				},
				Arguments: []ast.Expression{
					&ast.IntegerLiteral{
						Token: lexer.Token{Type: lexer.INT_CONST, Literal: "1"},
						Value: 1,
					},
					&ast.IntegerLiteral{
						Token: lexer.Token{Type: lexer.INT_CONST, Literal: "2"},
						Value: 2,
					},
				},
			},
		},
		{
			input: "(x + y)@String.concat(\"hello\")",
			expected: &ast.StaticDispatch{
				Token: lexer.Token{Type: lexer.AT, Literal: "@"},
				Receiver: &ast.InfixExpression{
					Token:    lexer.Token{Type: lexer.PLUS, Literal: "+"},
					Operator: "+",
					Left: &ast.ObjectIdentifier{
						Token: lexer.Token{Type: lexer.OBJECTID, Literal: "x"},
						Value: "x",
					},
					Right: &ast.ObjectIdentifier{
						Token: lexer.Token{Type: lexer.OBJECTID, Literal: "y"},
						Value: "y",
					},
				},
				Type: &ast.TypeIdentifier{
					Token: lexer.Token{Type: lexer.TYPEID, Literal: "String"},
					Value: "String",
				},
				Method: &ast.ObjectIdentifier{
					Token: lexer.Token{Type: lexer.OBJECTID, Literal: "concat"},
					Value: "concat",
				},
				Arguments: []ast.Expression{
					&ast.StringLiteral{
						Token: lexer.Token{Type: lexer.STR_CONST, Literal: "\"hello\""},
						Value: "hello",
					},
				},
			},
		},
		{
			input: "self",
			expected: &ast.ObjectIdentifier{
				Token: lexer.Token{Type: lexer.SELF, Literal: "self"},
				Value: "self",
			},
		},
		{
			input: "new SELF_TYPE",
			expected: &ast.NewExpression{
				Token: lexer.Token{Type: lexer.NEW, Literal: "new"},
				Type: &ast.TypeIdentifier{
					Token: lexer.Token{Type: lexer.SELF_TYPE, Literal: "SELF_TYPE"},
					Value: "SELF_TYPE",
				},
			},
		},
		{
			input: "let x : Int <- 42 in x",
			expected: &ast.LetExpression{
				Token: lexer.Token{Type: lexer.LET, Literal: "let"},
				Bindings: []*ast.Binding{
					{
						Token: lexer.Token{Type: lexer.OBJECTID, Literal: "x"},
						Name: &ast.ObjectIdentifier{
							Token: lexer.Token{Type: lexer.OBJECTID, Literal: "x"},
							Value: "x",
						},
						Type: &ast.TypeIdentifier{
							Token: lexer.Token{Type: lexer.TYPEID, Literal: "Int"},
							Value: "Int",
						},
						Init: &ast.IntegerLiteral{
							Token: lexer.Token{Type: lexer.INT_CONST, Literal: "42"},
							Value: 42,
						},
					},
				},
				In: &ast.ObjectIdentifier{
					Token: lexer.Token{Type: lexer.OBJECTID, Literal: "x"},
					Value: "x",
				},
			},
		},
		{
			input: "let x : Int, y : String <- \"hello\" in y",
			expected: &ast.LetExpression{
				Token: lexer.Token{Type: lexer.LET, Literal: "let"},
				Bindings: []*ast.Binding{
					{
						Token: lexer.Token{Type: lexer.OBJECTID, Literal: "x"},
						Name: &ast.ObjectIdentifier{
							Token: lexer.Token{Type: lexer.OBJECTID, Literal: "x"},
							Value: "x",
						},
						Type: &ast.TypeIdentifier{
							Token: lexer.Token{Type: lexer.TYPEID, Literal: "Int"},
							Value: "Int",
						},
						Init: nil, // No initializer for 'x'
					},
					{
						Token: lexer.Token{Type: lexer.OBJECTID, Literal: "y"},
						Name: &ast.ObjectIdentifier{
							Token: lexer.Token{Type: lexer.OBJECTID, Literal: "y"},
							Value: "y",
						},
						Type: &ast.TypeIdentifier{
							Token: lexer.Token{Type: lexer.TYPEID, Literal: "String"},
							Value: "String",
						},
						Init: &ast.StringLiteral{
							Token: lexer.Token{Type: lexer.STR_CONST, Literal: "\"hello\""},
							Value: "hello",
						},
					},
				},
				In: &ast.ObjectIdentifier{
					Token: lexer.Token{Type: lexer.OBJECTID, Literal: "y"},
					Value: "y",
				},
			},
		},
		{
			input: "f(): Int { 42 }",
			expected: &ast.Method{
				Name: &ast.ObjectIdentifier{
					Token: lexer.Token{Type: lexer.OBJECTID, Literal: "f"},
					Value: "f",
				},
				Formals: []*ast.Formal{},
				Return: &ast.TypeIdentifier{
					Token: lexer.Token{Type: lexer.TYPEID, Literal: "Int"},
					Value: "Int",
				},
				BodyExpr: &ast.IntegerLiteral{
					Token: lexer.Token{Type: lexer.INT_CONST, Literal: "42"},
					Value: 42,
				},
			},
		},
		{
			input: "g(x : String): Bool { true }",
			expected: &ast.Method{
				Name: &ast.ObjectIdentifier{
					Token: lexer.Token{Type: lexer.OBJECTID, Literal: "g"},
					Value: "g",
				},
				Formals: []*ast.Formal{
					{
						Token: lexer.Token{Type: lexer.OBJECTID, Literal: "x"},
						Name: &ast.ObjectIdentifier{
							Token: lexer.Token{Type: lexer.OBJECTID, Literal: "x"},
							Value: "x",
						},
						Type: &ast.TypeIdentifier{
							Token: lexer.Token{Type: lexer.TYPEID, Literal: "String"},
							Value: "String",
						},
					},
				},
				Return: &ast.TypeIdentifier{
					Token: lexer.Token{Type: lexer.TYPEID, Literal: "Bool"},
					Value: "Bool",
				},
				BodyExpr: &ast.BooleanLiteral{
					Token: lexer.Token{Type: lexer.BOOL_CONST, Literal: "true"},
					Value: true,
				},
			},
		},
		{
			input: "h(x : Int, y : String): SELF_TYPE { self }",
			expected: &ast.Method{
				Name: &ast.ObjectIdentifier{
					Token: lexer.Token{Type: lexer.OBJECTID, Literal: "h"},
					Value: "h",
				},
				Formals: []*ast.Formal{
					{
						Token: lexer.Token{Type: lexer.OBJECTID, Literal: "x"},
						Name: &ast.ObjectIdentifier{
							Token: lexer.Token{Type: lexer.OBJECTID, Literal: "x"},
							Value: "x",
						},
						Type: &ast.TypeIdentifier{
							Token: lexer.Token{Type: lexer.TYPEID, Literal: "Int"},
							Value: "Int",
						},
					},
					{
						Token: lexer.Token{Type: lexer.OBJECTID, Literal: "y"},
						Name: &ast.ObjectIdentifier{
							Token: lexer.Token{Type: lexer.OBJECTID, Literal: "y"},
							Value: "y",
						},
						Type: &ast.TypeIdentifier{
							Token: lexer.Token{Type: lexer.TYPEID, Literal: "String"},
							Value: "String",
						},
					},
				},
				Return: &ast.TypeIdentifier{
					Token: lexer.Token{Type: lexer.SELF_TYPE, Literal: "SELF_TYPE"},
					Value: "SELF_TYPE",
				},
				BodyExpr: &ast.ObjectIdentifier{
					Token: lexer.Token{Type: lexer.SELF, Literal: "self"},
					Value: "self",
				},
			},
		},
		{
			input: "xcar : Int <- 42;",
			expected: &ast.Attribute{
				Token: lexer.Token{Type: lexer.OBJECTID, Literal: "xcar"},
				Name: &ast.ObjectIdentifier{
					Token: lexer.Token{Type: lexer.OBJECTID, Literal: "xcar"},
					Value: "xcar",
				},
				Type: &ast.TypeIdentifier{
					Token: lexer.Token{Type: lexer.TYPEID, Literal: "Int"},
					Value: "Int",
				},
				Init: &ast.IntegerLiteral{
					Token: lexer.Token{Type: lexer.INT_CONST, Literal: "42"},
					Value: 42,
				},
			},
		},
		{
			input: "xcdr : List;",
			expected: &ast.Attribute{
				Token: lexer.Token{Type: lexer.OBJECTID, Literal: "xcdr"},
				Name: &ast.ObjectIdentifier{
					Token: lexer.Token{Type: lexer.OBJECTID, Literal: "xcdr"},
					Value: "xcdr",
				},
				Type: &ast.TypeIdentifier{
					Token: lexer.Token{Type: lexer.TYPEID, Literal: "List"},
					Value: "List",
				},
				Init: nil, // No initializer
			},
		},
    }

    for _, tt := range tests {
        l := lexer.NewLexer(strings.NewReader(tt.input))
        p := parser.New(l)
        fmt.Printf("Testing input: %q\n", tt.input)
        expr := p.ParseExpression(parser.LOWEST)

        // Log parser errors
        errors := p.Errors()
        if len(errors) > 0 {
            t.Errorf("Parser has %d errors:", len(errors))
            for _, msg := range errors {
                t.Errorf("Parser error: %q", msg)
            }
            t.FailNow()
        }

        // Validate expression type and value based on the expected type
        switch expected := tt.expected.(type) {
        case *ast.ObjectIdentifier:
            identifier, ok := expr.(*ast.ObjectIdentifier)
            if !ok {
                t.Fatalf("Expression is not an ObjectIdentifier. got=%T", expr)
            }
            if identifier.Value != expected.Value {
                t.Errorf("ObjectIdentifier value not %s. got=%s", expected.Value, identifier.Value)
            }

        case *ast.IntegerLiteral:
            intLit, ok := expr.(*ast.IntegerLiteral)
            if !ok {
                t.Fatalf("Expression is not an IntegerLiteral. got=%T", expr)
            }
            if intLit.Value != expected.Value {
                t.Errorf("IntegerLiteral value not %d. got=%d", expected.Value, intLit.Value)
            }

        case *ast.StringLiteral:
            strLit, ok := expr.(*ast.StringLiteral)
            if !ok {
                t.Fatalf("Expression is not a StringLiteral. got=%T", expr)
            }
            if strLit.Value != expected.Value {
                t.Errorf("StringLiteral value not %s. got=%s", expected.Value, strLit.Value)
            }

        case *ast.BooleanLiteral:
            boolLit, ok := expr.(*ast.BooleanLiteral)
            if !ok {
                t.Fatalf("Expression is not a BooleanLiteral. got=%T", expr)
            }
            if boolLit.Value != expected.Value {
                t.Errorf("BooleanLiteral value not %v. got=%v", expected.Value, boolLit.Value)
            }

        case *ast.AssignExpr:
            assign, ok := expr.(*ast.AssignExpr)
            if !ok {
                t.Fatalf("Expression is not an AssignExpr. got=%T", expr)
            }
            if assign.Name.Value != expected.Name.Value {
                t.Errorf("AssignExpr name not %s. got=%s", expected.Name.Value, assign.Name.Value)
            }
            validateExpression(t, expected.Value, assign.Value)

        case *ast.DynamicDispatch:
            dispatch, ok := expr.(*ast.DynamicDispatch)
            if !ok {
                t.Fatalf("Expression is not a DynamicDispatch. got=%T", expr)
            }
            validateExpression(t, expected.Receiver, dispatch.Receiver)
            validateExpression(t, expected.Method, dispatch.Method)
		case *ast.StaticDispatch:
			dispatch, ok := expr.(*ast.StaticDispatch)
			if !ok {
				t.Fatalf("Expression is not a StaticDispatch. got=%T", expr)
			}
			validateExpression(t, expected.Receiver, dispatch.Receiver)
			validateExpression(t, expected.Type, dispatch.Type)
			validateExpression(t, expected.Method, dispatch.Method)
        case *ast.IfExpression:
            ifExpr, ok := expr.(*ast.IfExpression)
            if !ok {
                t.Fatalf("Expression is not an IfExpression. got=%T", expr)
            }
            validateExpression(t, expected.Condition, ifExpr.Condition)
            validateExpression(t, expected.Consequence, ifExpr.Consequence)
            validateExpression(t, expected.Alternative, ifExpr.Alternative)

        case *ast.WhileExpression:
            whileExpr, ok := expr.(*ast.WhileExpression)
            if !ok {
                t.Fatalf("Expression is not a WhileExpression. got=%T", expr)
            }
            validateExpression(t, expected.Condition, whileExpr.Condition)
            validateExpression(t, expected.Body, whileExpr.Body)

        case *ast.Block:
            block, ok := expr.(*ast.Block)
            if !ok {
                t.Fatalf("Expression is not a Block. got=%T", expr)
            }
            if len(block.Expressions) != len(expected.Expressions) {
                t.Fatalf("Block expressions length mismatch. expected=%d, got=%d",
                    len(expected.Expressions), len(block.Expressions))
            }
            for i, exp := range expected.Expressions {
                validateExpression(t, exp, block.Expressions[i])
            }

        case *ast.LetExpression:
            letExpr, ok := expr.(*ast.LetExpression)
            if !ok {
                t.Fatalf("Expression is not a LetExpression. got=%T", expr)
            }
            if len(letExpr.Bindings) != len(expected.Bindings) {
                t.Fatalf("Let bindings length mismatch. expected=%d, got=%d",
                    len(expected.Bindings), len(letExpr.Bindings))
            }
            validateExpression(t, expected.In, letExpr.In)

        case *ast.CaseExpression:
            caseExpr, ok := expr.(*ast.CaseExpression)
            if !ok {
                t.Fatalf("Expression is not a CaseExpression. got=%T", expr)
            }
            validateExpression(t, expected.Expr, caseExpr.Expr)
            if len(caseExpr.Cases) != len(expected.Cases) {
                t.Fatalf("Case branches length mismatch. expected=%d, got=%d",
                    len(expected.Cases), len(caseExpr.Cases))
            }

        case *ast.NewExpression:
            newExpr, ok := expr.(*ast.NewExpression)
            if !ok {
                t.Fatalf("Expression is not a NewExpression. got=%T", expr)
            }
            if newExpr.Type.Value != expected.Type.Value {
                t.Errorf("NewExpression type not %s. got=%s", expected.Type.Value, newExpr.Type.Value)
            }
		case *ast.IsVoidExpression:
			isvoidExpr, ok := expr.(*ast.IsVoidExpression)
			if !ok {
				t.Fatalf("Expression is not an IsVoidExpression. got=%T", expr)
			}
			// Use your assertASTEqual function to compare the inner expressions
			// assertASTEqual(t, expected.Expr, isvoidExpr.Expr)
			if isvoidExpr.Expr.TokenLiteral() != expected.Expr.TokenLiteral() {
				t.Errorf("IsVoidExpression value not %s. got=%s", expected.Expr, isvoidExpr.Expr)
			}
		case *ast.InfixExpression:
			infixExpr, ok := expr.(*ast.InfixExpression)
			if !ok {
				t.Fatalf("Expression is not an InfixExpression. got=%T", expr)
			}
			//use your assertASTEqual function to compare the inner expressions
			assertASTEqual(t, expected.Left, infixExpr.Left)
			assertASTEqual(t, expected.Right, infixExpr.Right)
			if infixExpr.Operator != expected.Operator {
				t.Errorf("InfixExpression operator not %s. got=%s", expected.Operator, infixExpr.Operator)
			}
		case *ast.NegationExpression:
			actual, ok := expr.(*ast.NegationExpression)
			if !ok {
				t.Fatalf("expected NegationExpression, got %T", actual)
			}
			assertASTEqual(t, expected.Expr, actual.Expr)
		case *ast.Method:
			methodDef, ok := expr.(*ast.Method)
			if !ok {
				t.Fatalf("Expression is not a MethodDefinition. got=%T", expr)
			}
		
			// Compare method name
			if methodDef.Name.Value != expected.Name.Value {
				t.Errorf("Method name mismatch. expected=%s, got=%s", expected.Name.Value, methodDef.Name.Value)
			}
		
			// Compare formal parameters
			if len(methodDef.Formals) != len(expected.Formals) {
				t.Errorf("Number of parameters mismatch. expected=%d, got=%d", len(expected.Formals), len(methodDef.Formals))
			} else {
				for i, param := range methodDef.Formals {
					if i >= len(expected.Formals) {
						t.Errorf("Unexpected parameter %d: Name=%s, Type=%s", i, param.Name.Value, param.Type.Value)
						continue
					}
					expectedParam := expected.Formals[i]
					if param.Name.Value != expectedParam.Name.Value {
						t.Errorf("Parameter %d name mismatch. expected=%s, got=%s", i, expectedParam.Name.Value, param.Name.Value)
					}
					if param.Type.Value != expectedParam.Type.Value {
						t.Errorf("Parameter %d type mismatch. expected=%s, got=%s", i, expectedParam.Type.Value, param.Type.Value)
					}
				}
			}
		
			// Compare return type
			if methodDef.Return.Value != expected.Return.Value {
				t.Errorf("Return type mismatch. expected=%s, got=%s", expected.Return.Value, methodDef.Return.Value)
			}
		
			// Compare method body
			validateExpression(t, expected.BodyExpr, methodDef.BodyExpr)
		case *ast.Attribute:
			attrDef, ok := expr.(*ast.Attribute)
			if !ok {
				t.Fatalf("Expression is not an Attribute. got=%T", expr)
			}
		
			// Compare attribute name
			if attrDef.Name.Value != expected.Name.Value {
				t.Errorf("Attribute name mismatch. expected=%s, got=%s", expected.Name.Value, attrDef.Name.Value)
			}
		
			// Compare attribute type
			if attrDef.Type.Value != expected.Type.Value {
				t.Errorf("Attribute type mismatch. expected=%s, got=%s", expected.Type.Value, attrDef.Type.Value)
			}
		
			// Compare initializer (optional)
			if expected.Init == nil && attrDef.Init != nil {
				t.Errorf("Expected no initializer, but got one: %v", attrDef.Init)
			} else if expected.Init != nil && attrDef.Init == nil {
				t.Errorf("Expected an initializer, but got none.")
			} else if expected.Init != nil && attrDef.Init != nil {
				validateExpression(t, expected.Init, attrDef.Init)
			}
		case *ast.Class:
			classDef, ok := expr.(*ast.Class)
			if !ok {
				t.Fatalf("Expression is not a ClassDefinition. got=%T", expr)
			}
		
			// Compare class name
			if classDef.Name.Value != expected.Name.Value {
				t.Errorf("Class name mismatch. expected=%s, got=%s", expected.Name.Value, classDef.Name.Value)
			}
		
			// Compare parent class (optional)
			if expected.Parent == nil && classDef.Parent != nil {
				t.Errorf("Expected no parent class, but got one: %s", classDef.Parent.Value)
			} else if expected.Parent != nil && classDef.Parent == nil {
				t.Errorf("Expected parent class %s, but got none.", expected.Parent.Value)
			} else if expected.Parent != nil && classDef.Parent != nil {
				if classDef.Parent.Value != expected.Parent.Value {
					t.Errorf("Parent class mismatch. expected=%s, got=%s", expected.Parent.Value, classDef.Parent.Value)
				}
			}
		
			// Compare features
			if len(classDef.Features) != len(expected.Features) {
				t.Errorf("Number of features mismatch. expected=%d, got=%d", len(expected.Features), len(classDef.Features))
			} else {
				for i, feature := range classDef.Features {
					if i >= len(expected.Features) {
						t.Errorf("Unexpected feature at index %d: %v", i, feature)
						continue
					}
					expectedFeature := expected.Features[i]
					switch expectedFeature := expectedFeature.(type) {
					case *ast.Attribute:
						attrDef, ok := feature.(*ast.Attribute)
						if !ok {
							t.Errorf("Feature at index %d is not an AttributeDefinition. got=%T", i, feature)
							continue
						}
						validateAttribute(t, expectedFeature, attrDef)
					case *ast.Method:
						methodDef, ok := feature.(*ast.Method)
						if !ok {
							t.Errorf("Feature at index %d is not a MethodDefinition. got=%T", i, feature)
							continue
						}
						validateMethod(t, expectedFeature, methodDef)
					default:
						t.Errorf("Unsupported feature type at index %d: %T", i, expectedFeature)
					}
				}
			}
		case *ast.Program:
			program, ok := expr.(*ast.Program)
			if !ok {
				t.Fatalf("Expression is not a Program. got=%T", expr)
			}
		
			// Compare the number of classes
			if len(program.Classes) != len(expected.Classes) {
				t.Errorf("Number of classes mismatch. expected=%d, got=%d", len(expected.Classes), len(program.Classes))
			} else {
				for i, class := range program.Classes {
					if i >= len(expected.Classes) {
						t.Errorf("Unexpected class at index %d: Name=%s", i, class.Name.Value)
						continue
					}
					expectedClass := expected.Classes[i]
					validateClass(t, expectedClass, class)
				}
			}
        default:
            t.Fatalf("Unexpected expression type: %T", tt.expected)
        }
    }
}

// Helper function to validate expressions
func validateExpression(t *testing.T, expected, actual ast.Expression) {
    if expected == nil && actual == nil {
        return
    }
    if expected == nil || actual == nil {
        t.Fatalf("One of the expressions is nil\nexpected=%+v\nactual=%+v", expected, actual)
    }

    switch exp := expected.(type) {
    case *ast.ObjectIdentifier:
        id, ok := actual.(*ast.ObjectIdentifier)
        if !ok {
            t.Fatalf("Expected ObjectIdentifier, got=%T", actual)
        }
        if id.Value != exp.Value {
            t.Errorf("ObjectIdentifier value not %s. got=%s", exp.Value, id.Value)
        }
    case *ast.IntegerLiteral:
        lit, ok := actual.(*ast.IntegerLiteral)
        if !ok {
            t.Fatalf("Expected IntegerLiteral, got=%T", actual)
        }
        if lit.Value != exp.Value {
            t.Errorf("IntegerLiteral value not %d. got=%d", exp.Value, lit.Value)
        }
	case *ast.StringLiteral:
		lit, ok := actual.(*ast.StringLiteral)
		if !ok {
			t.Fatalf("Expected StringLiteral, got=%T", actual)
		}
		if lit.Value != exp.Value {
			t.Errorf("StringLiteral value not %s. got=%s", exp.Value, lit.Value)
		}
	case *ast.TypeIdentifier:
		lit, ok := actual.(*ast.TypeIdentifier)
		if !ok {
			t.Fatalf("Expected TypeIdentifier, got=%T", actual)
		}
		if lit.Value != exp.Value {
			t.Errorf("TypeIdentifier value not %s. got=%s", exp.Value, lit.Value)
		}
	}
}

func assertASTEqual(t *testing.T, expected, actual ast.Expression) {
    switch expected := expected.(type) {
    case *ast.IntegerLiteral:
        actual, ok := actual.(*ast.IntegerLiteral)
        if !ok {
            t.Fatalf("expected IntegerLiteral, got %T", actual)
        }
        if expected.Value != actual.Value {
            t.Errorf("IntegerLiteral value mismatch. expected=%d, got=%d", expected.Value, actual.Value)
        }

    case *ast.StringLiteral:
        actual, ok := actual.(*ast.StringLiteral)
        if !ok {
            t.Fatalf("expected StringLiteral, got %T", actual)
        }
        if expected.Value != actual.Value {
            t.Errorf("StringLiteral value mismatch. expected=%s, got=%s", expected.Value, actual.Value)
        }

    case *ast.BooleanLiteral:
        actual, ok := actual.(*ast.BooleanLiteral)
        if !ok {
            t.Fatalf("expected BooleanLiteral, got %T", actual)
        }
        if expected.Value != actual.Value {
            t.Errorf("BooleanLiteral value mismatch. expected=%t, got=%t", expected.Value, actual.Value)
        }

    case *ast.ObjectIdentifier:
        actual, ok := actual.(*ast.ObjectIdentifier)
        if !ok {
            t.Fatalf("expected ObjectIdentifier, got %T", actual)
        }
        if expected.Value != actual.Value {
            t.Errorf("ObjectIdentifier value mismatch. expected=%s, got=%s", expected.Value, actual.Value)
        }

    case *ast.InfixExpression:
        actual, ok := actual.(*ast.InfixExpression)
        if !ok {
            t.Fatalf("expected InfixExpression, got %T", actual)
        }
        if expected.Operator != actual.Operator {
            t.Errorf("InfixExpression operator mismatch. expected=%s, got=%s", expected.Operator, actual.Operator)
        }
        assertASTEqual(t, expected.Left, actual.Left)
        assertASTEqual(t, expected.Right, actual.Right)
	case *ast.NegationExpression:
        actual, ok := actual.(*ast.NegationExpression)
        if !ok {
            t.Fatalf("expected NegationExpression, got %T", actual)
        }
        assertASTEqual(t, expected.Expr, actual.Expr)

    default:
        t.Fatalf("unsupported AST node type: %T", expected)
    }
}

func validateAttribute(t *testing.T, expected *ast.Attribute, actual *ast.Attribute) {
    // Compare attribute name
    if actual.Name.Value != expected.Name.Value {
        t.Errorf("Attribute name mismatch. expected=%s, got=%s", expected.Name.Value, actual.Name.Value)
    }

    // Compare attribute type
    if actual.Type.Value != expected.Type.Value {
        t.Errorf("Attribute type mismatch. expected=%s, got=%s", expected.Type.Value, actual.Type.Value)
    }

    // Compare initializer (optional)
    if expected.Init == nil && actual.Init != nil {
        t.Errorf("Expected no Init, but got one: %v", actual.Init)
    } else if expected.Init != nil && actual.Init == nil {
        t.Errorf("Expected an Init, but got none.")
    } else if expected.Init != nil && actual.Init != nil {
        validateExpression(t, expected.Init, actual.Init)
    }
}

func validateMethod(t *testing.T, expected *ast.Method, actual *ast.Method) {
    // Compare method name
    if actual.Name.Value != expected.Name.Value {
        t.Errorf("Method name mismatch. expected=%s, got=%s", expected.Name.Value, actual.Name.Value)
    }

    // Compare formal parameters
    if len(actual.Formals) != len(expected.Formals) {
        t.Errorf("Number of parameters mismatch. expected=%d, got=%d", len(expected.Formals), len(actual.Formals))
    } else {
        for i, param := range actual.Formals {
            if i >= len(expected.Formals) {
                t.Errorf("Unexpected parameter %d: Name=%s, Type=%s", i, param.Name.Value, param.Type.Value)
                continue
            }
            expectedParam := expected.Formals[i]
            if param.Name.Value != expectedParam.Name.Value {
                t.Errorf("Parameter %d name mismatch. expected=%s, got=%s", i, expectedParam.Name.Value, param.Name.Value)
            }
            if param.Type.Value != expectedParam.Type.Value {
                t.Errorf("Parameter %d type mismatch. expected=%s, got=%s", i, expectedParam.Type.Value, param.Type.Value)
            }
        }
    }

    // Compare return type
    if actual.Return.Value != expected.Return.Value {
        t.Errorf("Return type mismatch. expected=%s, got=%s", expected.Return.Value, actual.Return.Value)
    }

    // Compare method body
    validateExpression(t, expected.BodyExpr, actual.BodyExpr)
}
func validateClass(t *testing.T, expected *ast.Class, actual *ast.Class) {
    // Compare class name
    if actual.Name.Value != expected.Name.Value {
        t.Errorf("Class name mismatch. expected=%s, got=%s", expected.Name.Value, actual.Name.Value)
    }

    // Compare parent class (optional)
    if expected.Parent == nil && actual.Parent != nil {
        t.Errorf("Expected no parent class, but got one: %s", actual.Parent.Value)
    } else if expected.Parent != nil && actual.Parent == nil {
        t.Errorf("Expected parent class %s, but got none.", expected.Parent.Value)
    } else if expected.Parent != nil && actual.Parent != nil {
        if actual.Parent.Value != expected.Parent.Value {
            t.Errorf("Parent class mismatch. expected=%s, got=%s", expected.Parent.Value, actual.Parent.Value)
        }
    }

    // Compare features
    if len(actual.Features) != len(expected.Features) {
        t.Errorf("Number of features mismatch. expected=%d, got=%d", len(expected.Features), len(actual.Features))
    } else {
        for i, feature := range actual.Features {
            if i >= len(expected.Features) {
                t.Errorf("Unexpected feature at index %d: %v", i, feature)
                continue
            }
            expectedFeature := expected.Features[i]
            switch expectedFeature := expectedFeature.(type) {
            case *ast.Attribute:
                attrDef, ok := feature.(*ast.Attribute)
                if !ok {
                    t.Errorf("Feature at index %d is not an AttributeDefinition. got=%T", i, feature)
                    continue
                }
                validateAttribute(t, expectedFeature, attrDef)
            case *ast.Method:
                methodDef, ok := feature.(*ast.Method)
                if !ok {
                    t.Errorf("Feature at index %d is not a MethodDefinition. got=%T", i, feature)
                    continue
                }
                validateMethod(t, expectedFeature, methodDef)
            default:
                t.Errorf("Unsupported feature type at index %d: %T", i, expectedFeature)
            }
        }
    }
}



func TestParseProgram(t *testing.T) {
    input :=  `
	class Main {
			n : Int;			
			fib(n : Int) : Int {
			{
			n <- 10;
				if n <= 1 then
					n
				else
					Main.fib(n - 1) + Main.fib(n - 2)
				fi
}
			};

			main() : Object {
				{
					n <- 10;
					Main.fib(n);
				}
			};
		};
`

    // Expected AST
    expected := &ast.Program{
        Token: lexer.Token{Type: lexer.CLASS, Literal: "class"},
        Classes: []*ast.Class{
            {
                Token: lexer.Token{Type: lexer.CLASS, Literal: "class"},
                Name: &ast.TypeIdentifier{
                    Token: lexer.Token{Type: lexer.TYPEID, Literal: "Standalone"},
                    Value: "Standalone",
                },
                Features: []ast.Feature{
                    &ast.Attribute{
                        Token: lexer.Token{Type: lexer.OBJECTID, Literal: "x"},
                        Name: &ast.ObjectIdentifier{
                            Token: lexer.Token{Type: lexer.OBJECTID, Literal: "x"},
                            Value: "x",
                        },
                        Type: &ast.TypeIdentifier{
                            Token: lexer.Token{Type: lexer.TYPEID, Literal: "Int"},
                            Value: "Int",
                        },
                        Init: &ast.IntegerLiteral{
                            Token: lexer.Token{Type: lexer.INT_CONST, Literal: "42"},
                            Value: 42,
                        },
                    },
                },
            },
            {
                Token: lexer.Token{Type: lexer.CLASS, Literal: "class"},
                Name: &ast.TypeIdentifier{
                    Token: lexer.Token{Type: lexer.TYPEID, Literal: "Main"},
                    Value: "Main",
                },
                Features: []ast.Feature{
                    &ast.Method{
                        Name: &ast.ObjectIdentifier{
                            Token: lexer.Token{Type: lexer.OBJECTID, Literal: "main"},
                            Value: "main",
                        },
                        Return: &ast.TypeIdentifier{
                            Token: lexer.Token{Type: lexer.TYPEID, Literal: "Int"},
                            Value: "Int",
                        },
                        BodyExpr: &ast.LetExpression{
                            Token: lexer.Token{Type: lexer.LET, Literal: "let"},
                            Bindings: []*ast.Binding{
                                {
                                    Token: lexer.Token{Type: lexer.OBJECTID, Literal: "s"},
                                    Name: &ast.ObjectIdentifier{
                                        Token: lexer.Token{Type: lexer.OBJECTID, Literal: "s"},
                                        Value: "s",
                                    },
                                    Type: &ast.TypeIdentifier{
                                        Token: lexer.Token{Type: lexer.TYPEID, Literal: "String"},
                                        Value: "String",
                                    },
                                    Init: &ast.StringLiteral{
                                        Token: lexer.Token{Type: lexer.STR_CONST, Literal: "hello"},
                                        Value: "hello",
                                    },
                                },
                            },
                            In: &ast.DynamicDispatch{
                                Token: lexer.Token{Type: lexer.DOT, Literal: "."},
                                Receiver: &ast.ObjectIdentifier{
                                    Token: lexer.Token{Type: lexer.OBJECTID, Literal: "s"},
                                    Value: "s",
                                },
                                Method: &ast.ObjectIdentifier{
                                    Token: lexer.Token{Type: lexer.OBJECTID, Literal: "length"},
                                    Value: "length",
                                },
                                Arguments: []ast.Expression{},
                            },
                        },
                    },
                },
            },
        },
    }

    // Parse the input
    l := lexer.NewLexer(strings.NewReader(input))
	p := parser.New(l)

	fmt.Printf("Testing input: %q\n", input)
	program := p.ParseProgram()
    if len(p.Errors()) > 0 {
        t.Fatalf("Parser errors: %v",p.Errors())
    }


    // Normalize tokens in both the parsed and expected ASTs
    normalizeTokens(program)
    normalizeTokens(expected)

	for i, class := range program.Classes {
		fmt.Printf("Class %d: %s\n", i, class.Name.Value)
		for j, feature := range class.Features {
			fmt.Printf("  Feature %d: %T\n", j, feature)
			for k, binding := range class.Features {
				fmt.Printf("    Binding %d: %s\n", k, binding)
			}
		}
	}

    // Compare the parsed AST with the expected AST
    // if !reflect.DeepEqual(program, expected) {
    //     t.Errorf("Expected %v, but got %v", expected, program)
    // }
}
func normalizeTokens(node ast.Node) {
    switch n := node.(type) {
    case *ast.Program:
        for _, class := range n.Classes {
            normalizeTokens(class)
        }

    case *ast.Class:
        n.Token.Line = 0
        n.Token.Column = 0
        for _, feature := range n.Features {
            normalizeTokens(feature)
        }

    case *ast.Attribute:
        n.Token.Line = 0
        n.Token.Column = 0
        if n.Init != nil {
            normalizeTokens(n.Init)
        }

    case *ast.Method:
        for _, formal := range n.Formals {
            normalizeTokens(formal)
        }
        if n.BodyExpr != nil {
            normalizeTokens(n.BodyExpr)
        }

    case *ast.Formal:
        n.Token.Line = 0
        n.Token.Column = 0

    case *ast.LetExpression:
        n.Token.Line = 0
        n.Token.Column = 0
        for _, binding := range n.Bindings {
            normalizeTokens(binding)
        }
        if n.In != nil {
            normalizeTokens(n.In)
        }

    case *ast.Binding:
        n.Token.Line = 0
        n.Token.Column = 0
        if n.Init != nil {
            normalizeTokens(n.Init)
        }

    case *ast.DynamicDispatch:
        n.Token.Line = 0
        n.Token.Column = 0
        normalizeTokens(n.Receiver)
        for _, arg := range n.Arguments {
            normalizeTokens(arg)
        }

    case *ast.Block:
        n.Token.Line = 0
        n.Token.Column = 0
        for _, expr := range n.Expressions {
            normalizeTokens(expr)
        }

    case *ast.IntegerLiteral:
        n.Token.Line = 0
        n.Token.Column = 0

    case *ast.StringLiteral:
        n.Token.Line = 0
        n.Token.Column = 0

    case *ast.BooleanLiteral:
        n.Token.Line = 0
        n.Token.Column = 0

    case *ast.ObjectIdentifier:
        n.Token.Line = 0
        n.Token.Column = 0

    case *ast.TypeIdentifier:
        n.Token.Line = 0
        n.Token.Column = 0

    case *ast.InfixExpression:
        n.Token.Line = 0
        n.Token.Column = 0
        normalizeTokens(n.Left)
        normalizeTokens(n.Right)

    default:
        // Add cases for other AST nodes as needed
    }
}