package semant

import (
	"compilerProject/lexer"
	"compilerProject/parser"
	"compilerProject/parser/ast"
	"strings"
	"testing"
)

func TestClassRedefinition(t *testing.T) {
    program := &ast.Program{
        Classes: []*ast.Class{
            {Name: &ast.TypeIdentifier{Value: "Main"}},
            {Name: &ast.TypeIdentifier{Value: "Main"}},
        },
    }

    sa := NewSemanticAnalyser()
    sa.Analyze(program)

    // Update the expected error message to match the actual error message
    assertContainsError(t, sa.errors, "duplicate class definition: Main")
}

func TestAttributeValidation(t *testing.T) {
	cls := &ast.Class{
		Name: &ast.TypeIdentifier{Value: "Test"},
		Features: []ast.Feature{
			&ast.Attribute{
				Name: &ast.ObjectIdentifier{Value: "x"},
				Type: &ast.TypeIdentifier{Value: "Int"},
				Init: &ast.StringLiteral{Value: "hello"},
			},
		},
	}

	program := &ast.Program{Classes: []*ast.Class{cls}}
	sa := NewSemanticAnalyser()
	sa.Analyze(program)

	assertContainsError(t, sa.errors, "attribute x cannot be of type String, expected Int")
}

func TestMethodReturnType(t *testing.T) {
	method := &ast.Method{
		Name:     &ast.ObjectIdentifier{Value: "foo"},
		Return:   &ast.TypeIdentifier{Value: "Int"},
		BodyExpr: &ast.StringLiteral{Value: "wrong"},
	}

	cls := &ast.Class{
		Name:     &ast.TypeIdentifier{Value: "Test"},
		Features: []ast.Feature{method},
	}

	program := &ast.Program{Classes: []*ast.Class{cls}}
	sa := NewSemanticAnalyser()
	sa.Analyze(program)

	assertContainsError(t, sa.errors, "method foo is expected to return Int, found String")
}

func TestIfExpressionValidation(t *testing.T) {
	ifExpr := &ast.IfExpression{
		Condition:   &ast.IntegerLiteral{Value: 42},
		Consequence: &ast.IntegerLiteral{Value: 1},
		Alternative: &ast.IntegerLiteral{Value: 2},
	}

	cls := createClassWithExpression(ifExpr)
	program := &ast.Program{Classes: []*ast.Class{cls}}
	sa := NewSemanticAnalyser()
	sa.Analyze(program)

	assertContainsError(t, sa.errors, "condition of if statement is of type Int, expected Bool")
}

func TestWhileLoopValidation(t *testing.T) {
	whileExpr := &ast.WhileExpression{
		Condition: &ast.StringLiteral{Value: "invalid"},
		Body:      &ast.IntegerLiteral{Value: 5},
	}

	cls := createClassWithExpression(whileExpr)
	program := &ast.Program{Classes: []*ast.Class{cls}}
	sa := NewSemanticAnalyser()
	sa.Analyze(program)

	assertContainsError(t, sa.errors, "while condition must be Bool, got String")
}

func TestLetExpressionTypeCheck(t *testing.T) {
	letExpr := &ast.LetExpression{
		Bindings: []*ast.Binding{
			{
				Name: &ast.ObjectIdentifier{Value: "x"},
				Type: &ast.TypeIdentifier{Value: "Int"},
				Init: &ast.StringLiteral{Value: "wrong"},
			},
		},
		In: &ast.IntegerLiteral{Value: 42},
	}

	cls := createClassWithExpression(letExpr)
	program := &ast.Program{Classes: []*ast.Class{cls}}
	sa := NewSemanticAnalyser()
	sa.Analyze(program)

	assertContainsError(t, sa.errors, "Initializer type String does not conform to declared type Int for variable x")
}

func TestAssignmentValidation(t *testing.T) {
	assignExpr := &ast.AssignExpr{
		Name:  &ast.ObjectIdentifier{Value: "undefinedVar"},
		Value: &ast.IntegerLiteral{Value: 42},
	}

	cls := createClassWithExpression(assignExpr)
	program := &ast.Program{Classes: []*ast.Class{cls}}
	sa := NewSemanticAnalyser()
	sa.Analyze(program)

	assertContainsError(t, sa.errors, "undefined variable undefinedVar in assignment")
}

func TestBinaryOperators(t *testing.T) {
	tests := []struct {
		operator string
		left     ast.Expression
		right    ast.Expression
		expected string
	}{
		{"+", &ast.StringLiteral{}, &ast.IntegerLiteral{}, "operator + applied to non-Int types"},
		{"<", &ast.IntegerLiteral{}, &ast.StringLiteral{}, "comparison between Int and String"},
	}

	for _, tt := range tests {
		expr := &ast.InfixExpression{
			Left:     tt.left,
			Right:    tt.right,
			Operator: tt.operator,
		}

		cls := createClassWithExpression(expr)
		program := &ast.Program{Classes: []*ast.Class{cls}}
		sa := NewSemanticAnalyser()
		sa.Analyze(program)

		assertContainsError(t, sa.errors, tt.expected)
	}
}

func TestMethodParameters(t *testing.T) {
	method := &ast.Method{
		Name: &ast.ObjectIdentifier{Value: "foo"},
		Formals: []*ast.Formal{
			{Name: &ast.ObjectIdentifier{Value: "x"}, Type: &ast.TypeIdentifier{Value: "Int"}},
			{Name: &ast.ObjectIdentifier{Value: "x"}, Type: &ast.TypeIdentifier{Value: "String"}},
		},
		Return:   &ast.TypeIdentifier{Value: "Object"},
		BodyExpr: &ast.IntegerLiteral{Value: 42},
	}

	cls := &ast.Class{
		Name:     &ast.TypeIdentifier{Value: "Test"},
		Features: []ast.Feature{method},
	}

	program := &ast.Program{Classes: []*ast.Class{cls}}
	sa := NewSemanticAnalyser()
	sa.Analyze(program)

	assertContainsError(t, sa.errors, "argument x in method foo is already defined")
}

func TestNewExpressionValidation(t *testing.T) {
	newExpr := &ast.NewExpression{
		Type: &ast.TypeIdentifier{Value: "UndefinedType"},
	}

	cls := createClassWithExpression(newExpr)
	program := &ast.Program{Classes: []*ast.Class{cls}}
	sa := NewSemanticAnalyser()
	sa.Analyze(program)

	assertContainsError(t, sa.errors, "undefined type UndefinedType in new expression")
}

// Helpers
func createClassWithExpression(expr ast.Expression) *ast.Class {
	return &ast.Class{
		Name: &ast.TypeIdentifier{Value: "Main"},
		Features: []ast.Feature{
			&ast.Method{
				Name:     &ast.ObjectIdentifier{Value: "main"},
				Return:   &ast.TypeIdentifier{Value: "Object"},
				BodyExpr: expr,
			},
		},
	}
}

func assertContainsError(t *testing.T, errors []string, substr string) {
	t.Helper()
	for _, err := range errors {
		if strings.Contains(err, substr) {
			return
		}
	}
	t.Errorf("Expected error containing %q, got %v", substr, errors)
}

func TestFullPipelineSemanticAnalysis(t *testing.T) {
    tests := []struct {
        name         string
        input        string
        expectErrors bool
    }{
        {
            name: "Valid simple program",
            input: `
                class Main  {
                    main() : Object {
                        42
                    };
                };
            `,
            expectErrors: false,
        },
        {
            name: "Duplicate class definition",
            input: `
                class Main {};
                class Main {};
            `,
            expectErrors: true,
        },
        {
            name: "Attribute type mismatch",
            input: `
                class Main {
                    x : Int <- "hello";
                    main() : Object { x };
                };
            `,
            expectErrors: true,
        },
        {
            name: "Method return type mismatch",
            input: `
                class Main {
                    sum(a : Int, b : Int) : Int {
                        "wrong_type"
                    };
                    main() : String { 1 };
                };
            `,
            expectErrors: true,
        },
		{
			name: "Valid array creation and use",
			input: `
				class Main {
					main() : Int {
						let arr : Array[Int] <- new Array[Int](10) in {
						
							arr[0] <- 5;
							arr[1] <- 10;
							arr[2] <- arr[0] + arr[1];
							arr[2]
		
						}
					};
				};
			`,
			expectErrors: false,
		},
		
		{
			name: "Invalid array element type",
			input: `
				class Main {
					main() : Int {
						let arr : Array[NonExistentType] <- new Array[NonExistentType](10) in {
							0
						}
					};
				};
			`,
			expectErrors: true,
		},
		
		{
			name: "Array size not an Int",
			input: `
				class Main {
					main() : Int {
						let arr : Array[Int] <- new Array[Int]("ten") in {
							0
						}
					};
				};
			`,
			expectErrors: true,
		},
		
		{
			name: "Array index not an Int",
			input: `
				class Main {
					main() : Int {
						let arr : Array[Int] <- new Array[Int](10) in {
							arr["zero"] <- 5;
							0
						}
					};
				};
			`,
			expectErrors: true,
		},
		
		{
			name: "Accessing non-array with index",
			input: `
				class Main {
					main() : Int {
						let x : Int <- 5 in {
							x[0] <- 10;
							0
						}
					};
				};
			`,
			expectErrors: true,
		},
		
		{
			name: "Array element type mismatch in assignment",
			input: `
				class Main {
					main() : Int {
						let arr : Array[Int] <- new Array[Int](10) in {
							arr[0] <- "string";
							0
						}
					};
				};
			`,
			expectErrors: true,
		},
		
		
		{
			name: "Array assignment type mismatch",
			input: `
				class Main {
					main() : Int {
						let
							intArr : Array[Int] <- new Array[Int](5),
							strArr : Array[String] <- new Array[String](5)
						in {
							intArr <- strArr;
							0
						}
					};
				};
			`,
			expectErrors: true,
		},
		
        {
            name: "If condition non-boolean",
            input: `
                class Main {
                    main() : Object {
                        if 42 then 1 else 2 fi
                    };
                };
            `,
            expectErrors: true,
        },
        {
            name: "Invalid assignment",
            input: `
                class Main {
                    main() : Object {
                        x <- "hello"
                    };
                };
            `,
            expectErrors: true,
        },
        {
            name: "Invalid binary operation",
            input: `
                class Main {
                    main() : Object {
                        "hello" + 5
                    };
                };
            `,
            expectErrors: true,
        },
        {
            name: "Invalid new expression",
            input: `
                class Main {
                    main() : Object {
                        new UndefinedType
                    };
                };
            `,
            expectErrors: true,
        },
        {
            name: "While loop with non-bool condition",
            input: `
                class Main {
                    main() : Object {
                        while 42 loop 1 pool
                    };
                };
            `,
            expectErrors: true,
        },
        {
            name: "Let binding type mismatch",
            input: `
                class Main {
                    main() : Object {
                        let x : Int <- "wrong" in x
                    };
                };
            `,
            expectErrors: true,
        },
        {
            name: "Duplicate method parameters",
            input: `
                class Main {
                    bad(a : Int, a : String) : Object { 1 };
                    main() : Object { 1 };
                };
            `,
            expectErrors: true,
        },
        {
            name: "Valid inheritance",
            input: `
                class Animal {};
                class Dog inherits Animal {};
                class Main {
                    makePet() : Animal { new Dog };
                    main() : Object { new Animal };
                };
            `,
            expectErrors: false,
        },
        {
            name: "Invalid inheritance",
            input: `
                class Illegal inherits Int {};
                class Main { main() : Object { new Illegal };
                 };
            `,
            expectErrors: true,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            // Setup pipeline
            l := lexer.NewLexer(strings.NewReader(tt.input))
            p := parser.New(l)
            program := p.ParseProgram()

            // Check parser errors first
            if len(p.Errors()) > 0 {
                t.Fatalf("Parser errors:\n%v", strings.Join(p.Errors(), "\n"))
            }

            // Run semantic analysis
            sa := NewSemanticAnalyser()
            sa.Analyze(program)

            // Validate results
            errors := sa.Errors()
            if tt.expectErrors {
                if len(errors) == 0 {
                    t.Fatal("Expected semantic errors but none found")
                }
            } else {
                if len(errors) > 0 {
                    t.Fatalf("Unexpected semantic errors:\n%v", strings.Join(errors, "\n"))
                }
            }
        })
    }
}

func TestValidComplexProgram(t *testing.T) {
	input := `

	class B inherits C {
    foo() : Bool {
        
            if true then false else true fi

    };
};

class A inherits B {
    method1() : Bool {
        -- Here we force the dispatch to use B's implementation of foo.
        self@B.foo()
    };
};

class C{};

class Main {
    main() : Bool {
    false
    };
};
	`

	l := lexer.NewLexer(strings.NewReader(input))
	p := parser.New(l)
	program := p.ParseProgram()

	if len(p.Errors()) > 0 {
		t.Fatalf("Parser errors:\n%v", strings.Join(p.Errors(), "\n"))
	}

	sa := NewSemanticAnalyser()
	sa.Analyze(program)

	if len(sa.Errors()) > 0 {
		t.Fatalf("Unexpected semantic errors:\n%v", strings.Join(sa.Errors(), "\n"))
	}
}

func TestSemanticAnalysis(t *testing.T) {
	testCases := []struct {
		name  string
		input string
		valid bool // true if the input is valid, false if invalid
	}{
		{
			name: "ValidProgram",
			input: `
                class B inherits C{
    method() : Int { 0 };
    };

    class C {
    method_1() : Int { 0 };
    };
    
    class Main{

    b : B <- new B;
    x : B  <- new B;
    l : Int <- 0;
    io : IO <- new IO;

    main() : Int {
    {
    case x of
    b : B => {
    0
    }
    l : Int => {
        io.out_int(10);
        0
    }
esac;
0
}
    };
};
            `,
			valid: true,
		},
		{
			name: "ValidLoop",
			input: `
                class Main {
                    main() : Int {
                        {
                            let i : Int <- 5 in {
                                while (i < 0) loop
                                    i <- i - 1
                                pool;
                                i
                            };
                        }
                    };
                };
            `,
			valid: true,
		},
		{
			name: "ValidCondition",
			input: `
                class Main {
                    main() : Int {
                        {
                            let cond : Bool <- true in {
                                if cond then
                                    1
                                else
                                    0
                                fi
                            };
                        }
                    };
                };
            `,
			valid: true,
		},
		{
			name: "ValidMethodCall",
			input: `
                class Main {
                    add(x : Int, y : Int) : Int {
                        x + y
                    };
                    main() : Int {
                        {
                            self.add(1, 2)
                        }
                    };
                };
            `,
			valid: true,
		},
		{
			name: "InvalidProgram",
			input: `
                class Main {
                    main() : Int {
                        {
                            let x : Int <- "string" in {
                                x
                            };
                        }
                    };
                };
            `,
			valid: false,
		},
		{
			name: "InvalidLoop",
			input: `
                class Main {
                    main() : Int {
                        {
                            let i : Int <- 5 in {
                                while (i < 0) loop
                                    i <- i - "string"
                                pool;
                                i
                            };
                        }
                    };
                };
            `,
			valid: false,
		},
		{
			name: "InvalidCondition",
			input: `
                class Main {
                    main() : Int {
                        {
                            let cond : Int <- 1 in {
                                if cond then
                                    1
                                else
                                    0
                                fi
                            };
                        }
                    };
                };
            `,
			valid: false,
		},
		{
			name: "InvalidMethodCall",
			input: `
                class Main {
                    add(x : Int, y : Int) : Int {
                        x + y
                    };
                    main() : Int {
                        {
                            self.add(1)
                        }
                    };
                };
            `,
			valid: false,
		},
		{
			name: "ValidNestedLoops",
			input: `
			class Main {
    main() : Object {
        {
            let x: Int <- 0 in
            let y: Int <- 0 in
            while (x < 5) loop {
                y <- 0;
                while (y < 3) loop {
                    -- Print some output for debugging purposes
                    y <- y + 1;
                } pool;
                x <- x + 1;
            } pool;
        }
    };
};
            `,
			valid: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			l := lexer.NewLexer(strings.NewReader(tc.input))
			p := parser.New(l)
			program := p.ParseProgram()
			if len(p.Errors()) > 0 {
				t.Fatalf("Parser errors:\n%v", strings.Join(p.Errors(), "\n"))
			}

			sa := NewSemanticAnalyser()
			sa.Analyze(program)

			if tc.valid && len(sa.Errors()) > 0 {
				t.Fatalf("Unexpected semantic errors:\n%v", strings.Join(sa.Errors(), "\n"))
			} else if !tc.valid && len(sa.Errors()) == 0 {
				t.Fatalf("Expected semantic errors but got none")
			}
		})
	}
}

func TestSemanticAnalysis_(t *testing.T) {
	testCases := []struct {
		name  string
		input string
		valid bool // true if the input is valid, false if invalid
	}{
		// Valid Cases
		{
			name: "ValidVariableDeclaration",
			input: `
                class Main {
                    main() : Int {
                        let x : Int <- 10 in {
                            x
                        }
                    };
                };
            `,
			valid: true,
		},
		{
			name: "ValidMethodCall",
			input: `
                class Main {
                    add(x : Int, y : Int) : Int {
                        x + y
                    };
                    main() : Int {
                        self.add(1, 2)
                    };
                };
            `,
			valid: true,
		},
		{
			name: "ValidCondition",
			input: `
                class Main {
                    main() : Int {
                        let cond : Bool <- true in {
                            if cond then
                                1
                            else
                                0
                            fi
                        }
                    };
                };
            `,
			valid: true,
		},
		{
			name: "ValidSingleLoop",
			input: `
                class Main {
                    main() : Int {
                        let i : Int <- 5 in {
                            while (i < 0) loop
                                i <- i - 1
                            pool;
                            i
                        }
                    };
                };
            `,
			valid: true,
		},

		// Invalid Cases
		{
			name: "InvalidVariableDeclaration",
			input: `
                class Main {
                    main() : Int {
                        let x : Int <- "string" in {
                            x
                        }
                    };
                };
            `,
			valid: false,
		},
		{
			name: "InvalidMethodCall",
			input: `
                class Main {
                    add(x : Int, y : Int) : Int {
                        x + y
                    };
                    main() : Int {
                        self.add(1)
                    };
                };
            `,
			valid: false,
		},
		{
			name: "InvalidCondition",
			input: `
                class Main {
                    main() : Int {
                        let cond : Int <- 1 in {
                            if cond then
                                1
                            else
                                0
                            fi
                        }
                    };
                };
            `,
			valid: false,
		},
		{
			name: "InvalidSingleLoop",
			input: `
                class Main {
                    main() : Int {
                        let i : Int <- 5 in {
                            while (i < 0) loop
                                i <- i - "string"
                            pool;
                            i
                        }
                    };
                };
            `,
			valid: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			l := lexer.NewLexer(strings.NewReader(tc.input))
			p := parser.New(l)
			program := p.ParseProgram()
			if len(p.Errors()) > 0 {
				t.Fatalf("Parser errors:\n%v", strings.Join(p.Errors(), "\n"))
			}

			sa := NewSemanticAnalyser()
			sa.Analyze(program)

			if tc.valid && len(sa.Errors()) > 0 {
				t.Fatalf("Unexpected semantic errors:\n%v", strings.Join(sa.Errors(), "\n"))
			} else if !tc.valid && len(sa.Errors()) == 0 {
				t.Fatalf("Expected semantic errors but got none")
			}
		})
	}
}

func TestCaseBranches(t *testing.T) {
	testCases := []struct {
		name  string
		input string
		valid bool // true if the input is valid, false if invalid
	}{
		{
			name: "ValidCaseWithSubtyping",
			input: `
                class A  {
				x : Int <- 1;
				method_1() : Int{
				x
		};
				
		};
				class C inherits A {
				method_2() : Int{
				x
				};	
				};

               
                class Main {
                    main() : Bool {
                        (1 = 1 )
                        };
                    };`,
			valid: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			l := lexer.NewLexer(strings.NewReader(tc.input))
			p := parser.New(l)
			program := p.ParseProgram()
			if len(p.Errors()) > 0 {
				t.Fatalf("Parser errors:\n%v", strings.Join(p.Errors(), "\n"))
			}

			sa := NewSemanticAnalyser()
			sa.Analyze(program)
			PrintSymbolTable(sa.globalSymbolTable, "")

			if tc.valid && len(sa.Errors()) > 0 {
				t.Fatalf("Unexpected semantic errors:\n%v", strings.Join(sa.Errors(), "\n"))
			} else if !tc.valid && len(sa.Errors()) == 0 {
				t.Fatalf("Expected semantic errors but got none")
			}
		})
	}
}
