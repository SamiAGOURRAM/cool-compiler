package parser

import (
	"fmt"
	"strconv"

	"compilerProject/lexer"
	"compilerProject/parser/ast"
)

// Parser struct
type Parser struct {
	l         *lexer.Lexer
	curToken  lexer.Token
	peekToken lexer.Token
	errors    []string

	prefixParseFns map[lexer.TokenType]prefixParseFn
	infixParseFns  map[lexer.TokenType]infixParseFn
}

// Prefix and Infix Parse Function Types
type prefixParseFn func() ast.Expression
type infixParseFn func(ast.Expression) ast.Expression

// New creates a new Parser
func New(l *lexer.Lexer) *Parser {
	p := &Parser{
		l:              l,
		errors:         []string{},
		prefixParseFns: make(map[lexer.TokenType]prefixParseFn),
		infixParseFns:  make(map[lexer.TokenType]infixParseFn),
	}

	// Register prefix functions for basic components
	p.registerPrefix(lexer.INT_CONST, p.parseIntegerLiteral)
	p.registerPrefix(lexer.STR_CONST, p.parseStringLiteral)
	p.registerPrefix(lexer.BOOL_CONST, p.parseBooleanLiteral)
	p.registerPrefix(lexer.OBJECTID, p.parseIdentifier)
	p.registerPrefix(lexer.TYPEID, p.parseTypeIdentifier)
	p.registerPrefix(lexer.LBRACE, p.parseBlock) // Register parseBlock
	p.registerPrefix(lexer.CLASS, p.parseClass)




	p.registerPrefix(lexer.IF, p.parseIfExpression)
    p.registerPrefix(lexer.WHILE, p.parseWhileExpression)
    p.registerPrefix(lexer.LET, p.parseLetExpression)
    p.registerPrefix(lexer.CASE, p.parseCaseExpression)
    p.registerPrefix(lexer.NEW, p.parseNewExpression)
    p.registerPrefix(lexer.ISVOID, p.parseIsVoidExpression)
	p.registerPrefix(lexer.SELF, p.parseSelfExpression) // Register parseSelfExpression for 'self'

	p.registerPrefix(lexer.LPAREN, p.parseGroupedExpression)
    p.registerPrefix(lexer.NEG, p.parseNegationExpression)
    p.registerPrefix(lexer.NOT, p.parseNotExpression) // Register parseNegationExpression for NOT

	//  // Register infix functions
	 p.registerInfix(lexer.ASSIGN, p.parseAssignExpression)
	 p.registerInfix(lexer.DOT, p.parseDynamicDispatch)
	 p.registerInfix(lexer.AT, p.parseStaticDispatch) // Register parseStaticDispatch for '@'
	 p.registerInfix(lexer.PLUS, p.parseInfixExpression)
	 p.registerInfix(lexer.MINUS, p.parseInfixExpression)
	 p.registerInfix(lexer.TIMES, p.parseInfixExpression)
	 p.registerInfix(lexer.DIVIDE, p.parseInfixExpression)
	 p.registerInfix(lexer.LT, p.parseInfixExpression)
	 p.registerInfix(lexer.LE, p.parseInfixExpression)
	 p.registerInfix(lexer.EQ, p.parseInfixExpression)
	 p.registerInfix(lexer.AND, p.parseInfixExpression) // Register parseInfixExpression for AND
	 p.registerInfix(lexer.OR, p.parseInfixExpression)  // Logical OR
     p.registerInfix(lexer.LBRACKET, p.ParseArrayAccess)








	// Initialize current and peek tokens
	p.nextToken()
    p.nextToken()

	return p
}

func (p *Parser) Errors() []string {
	return p.errors
}

func (p *Parser) nextToken() {

	p.curToken = p.peekToken
	p.peekToken = p.l.NextToken()
}

func (p *Parser) curTokenIs(t lexer.TokenType) bool {
	return p.curToken.Type == t
}

func (p *Parser) peekTokenIs(t lexer.TokenType) bool {
	return p.peekToken.Type == t
}

func (p *Parser) expectAndPeek(t lexer.TokenType) bool {
    if p.peekTokenIs(t) {
        p.nextToken()
        return true
    }
    p.peekError(t)
    return false
}

func (p *Parser) expectCurrent(t lexer.TokenType) bool {
	if p.curTokenIs(t) {
		p.nextToken()
		return true
	}
	p.currentError(t)
	return false
}

func (p *Parser) peekError(t lexer.TokenType) {
	p.errors = append(p.errors, fmt.Sprintf("Expected next token to be %v, got %v line %d col %d", t, p.peekToken.Type, p.peekToken.Line, p.peekToken.Column))
}

func (p *Parser) currentError(t lexer.TokenType) {
	p.errors = append(p.errors, fmt.Sprintf("Expected current token to be %v, got %v line %d col %d", t, p.curToken.Type, p.peekToken.Line, p.peekToken.Column))
}

// registerPrefix registers a prefix parsing function for a token type
func (p *Parser) registerPrefix(tokenType lexer.TokenType, fn prefixParseFn) {
	p.prefixParseFns[tokenType] = fn
}

// registerInfix registers an infix parsing function for a token type
func (p *Parser) registerInfix(tokenType lexer.TokenType, fn infixParseFn) {
	p.infixParseFns[tokenType] = fn
}


func (p *Parser) ParseProgram() *ast.Program {

    fmt.Printf("Parsing program...\n")
    program := &ast.Program{
        Token: p.curToken,
    }

    // Parse class definitions until EOF
    for !p.curTokenIs(lexer.EOF) {
        fmt.Printf("Parsing next class...\n")
        class := p.parseClass()
        if class != nil {
            classDef, ok := class.(*ast.Class)
            if !ok {
				fmt.Print(p.curToken)
                p.currentError(lexer.CLASS)
                return nil
            }
            program.Classes = append(program.Classes, classDef)
            fmt.Printf("Parsed class: %s\n", classDef.Name.Value)
        } else {
            fmt.Printf("Failed to parse class.\n")
            return nil
        }

        // Move to the next token after the class definition
        // if !p.expectAndPeek(lexer.CLASS) && !p.curTokenIs(lexer.EOF) {
        //     p.nextToken()
        // }
    }

	// Merge predefined classes with user-defined classes
    // mergedClasses := make(map[string]*ast.Class)
    // for _, predefined := range PredefinedClasses {
    //     mergedClasses[predefined.Name.Value] = predefined
    // }
    // for _, userClass := range program.Classes {
    //     if _, exists := mergedClasses[userClass.Name.Value]; exists {
	// 		p.errors = append(p.errors, fmt.Sprintf("Redefinition of predefined class: %s", userClass.Name.Value))
    //         return nil
    //     }
    //     mergedClasses[userClass.Name.Value] = userClass
    // }

    // // Convert map back to slice
    // program.Classes = []*ast.Class{}
    // for _, class := range mergedClasses {
    //     program.Classes = append(program.Classes, class)
    // }

    fmt.Printf("Parsed %d classes.\n", len(program.Classes))
    return program
}


// ParseClass parses a class definition

func (p *Parser) parseClass() ast.Expression {
    fmt.Printf("Parsing class definition...\n")
    class := &ast.Class{
        Token: p.curToken,
    }

    // Parse the class name
    if !p.expectAndPeek(lexer.TYPEID) {
        return nil
    }
    class.Name = &ast.TypeIdentifier{
        Token: p.curToken,
        Value: p.curToken.Literal,
    }
    fmt.Printf("Parsed class name: %s\n", class.Name.Value)

    // Check for optional inheritance ('inherits')
    if p.peekTokenIs(lexer.INHERITS) {
        p.nextToken() // Consume 'inherits'
        fmt.Printf("Found INHERITS.\n")

        // Parse the parent class name
        if !p.expectAndPeek(lexer.TYPEID) {
            return nil
        }
        class.Parent = &ast.TypeIdentifier{
            Token: p.curToken,
            Value: p.curToken.Literal,
        }
        fmt.Printf("Parsed parent class: %s\n", class.Parent.Value)
    }

    // Expect '{' for the start of the feature list
    if !p.expectAndPeek(lexer.LBRACE) {
        return nil
    }
    fmt.Printf("Found LBRACE.\n")
    p.nextToken()

    // Parse the feature list
    for {
        // Check if we’ve reached the end of the feature list
        if p.curTokenIs(lexer.RBRACE) {
            fmt.Printf("Found RBRACE.\n")
            break
        }

        fmt.Printf("Parsing feature...\n")
        feature := p.parseFeature()
        if feature != nil {
            featureNode, ok := feature.(ast.Feature)
            if !ok {
                p.currentError(lexer.OBJECTID)
                return nil
            }
            // check if feature is method 
            if method, ok := featureNode.(*ast.Method); ok {
                // check if return.type is SELF_TYPE
                if method.Return.Value == "SELF_TYPE" {
                    // set return type to class name
                    method.Return.Value = class.Name.Value
                }
                // append method to class features 
                class.Features = append(class.Features, method)
            }else{
                class.Features = append(class.Features, featureNode)
            }

            fmt.Printf("Parsed feature: %T\n", featureNode)
        } else {
            fmt.Printf("Failed to parse feature.\n")
            return nil
        }

        // Expect a semicolon after each feature
        if !p.expectAndPeek(lexer.SEMI) {
            fmt.Printf("Error: Expected SEMICOLON, got %s\n", p.peekToken.Literal)
            return nil
        }
        fmt.Printf("Found SEMICOLON.\n")
        p.nextToken() // Advance to the next token
    }

    // Expect a semicolon after the closing brace
    if !p.expectAndPeek(lexer.SEMI) {
        fmt.Printf("Error: Expected SEMICOLON after class definition, got %s\n", p.peekToken.Literal)
        return nil
    }
    fmt.Printf("Found SEMICOLON after class definition.\n")
    p.nextToken() // Advance to the next token

    return class
}

// ParseAttribute parses an attribute declaration
func (p *Parser) ParseAttribute() ast.Feature {
    fmt.Printf("Parsing attribute...\n")
    attr := &ast.Attribute{Token: p.curToken}

    // Parse the attribute name
    if !p.curTokenIs(lexer.OBJECTID) {
        p.currentError(lexer.OBJECTID)
        return nil
    }
    attr.Name = &ast.ObjectIdentifier{Token: p.curToken, Value: p.curToken.Literal}
    fmt.Printf("Parsed attribute name: %s\n", attr.Name.Value)

    // Expect a colon after the name
    if !p.expectAndPeek(lexer.COLON) {
        fmt.Printf("Failed to find COLON after attribute name. Current token: %+v, Peek token: %+v\n", p.curToken, p.peekToken)
        return nil
    }
    fmt.Printf("Found COLON after attribute name.\n")

    // Parse the type identifier
    p.nextToken()
    if !p.curTokenIs(lexer.TYPEID) {
        p.currentError(lexer.TYPEID)
        return nil
    }
    
    var attrType ast.Type_  // Use the Type_ interface
    
    // Check if this is an array type (Array[ElementType])
    if p.curToken.Literal == "Array" && p.peekTokenIs(lexer.LBRACKET) {
        // This is an Array type
        arrayType := &ast.ArrayType{Token: p.curToken}
        
        // Move past '['
        p.nextToken()
        
        // Parse element type
        p.nextToken()
        if !p.curTokenIs(lexer.TYPEID) {
            p.currentError(lexer.TYPEID)
            return nil
        }
        
        arrayType.ElementType = &ast.TypeIdentifier{
            Token: p.curToken,
            Value: p.curToken.Literal,
        }
        
        // Expect closing bracket
        if !p.expectAndPeek(lexer.RBRACKET) {
            return nil
        }
        
        attrType = arrayType
        fmt.Printf("Parsed array type: Array[%s]\n", arrayType.ElementType.Value)
    } else {
        // This is a regular type
        attrType = &ast.TypeIdentifier{
            Token: p.curToken,
            Value: p.curToken.Literal,
        }
        fmt.Printf("Parsed regular type: %s\n", attrType.GetValue())
    }
    
    attr.Type = attrType
    
    // Check for optional initialization expression (<- expr)
    if p.peekTokenIs(lexer.ASSIGN) {
        p.nextToken() // Consume '<-'
        fmt.Printf("Found ASSIGN token. Parsing initialization expression... %+v\n", p.peekToken)
        p.nextToken()
        attr.Init = p.ParseExpression(LOWEST)
        fmt.Printf("Parsed initialization expression: %+v\n", attr.Init)
    } else {
        fmt.Printf("No initialization expression found.\n")
    }

    return attr
}

func (p *Parser) parseAssignExpression(left ast.Expression) ast.Expression {
    fmt.Printf("Parsing assignment expression...\n")
    expr := &ast.AssignExpr{
        Token: p.curToken, // The '<-' token
    }

    // Check what kind of expression is on the left
    switch leftExpr := left.(type) {
    case *ast.ObjectIdentifier:
        // Simple variable assignment
        expr.Name = leftExpr
    case *ast.ArrayAccess:
        // Array element assignment
        expr.LeftExpr = leftExpr
    default:
        // Invalid assignment target
        p.errors = append(p.errors, fmt.Sprintf("invalid assignment target: %T", left))
        return nil
    }

    // Parse the right-hand side (RHS)
    p.nextToken()
    fmt.Printf("Parsing RHS of assignment: %+v\n", p.curToken)
    expr.Value = p.ParseExpression(LOWEST)

    fmt.Printf("Parsed assignment expression: %+v\n", expr)
    return expr
}

func (p *Parser) parseDynamicDispatch(left ast.Expression) ast.Expression {
    fmt.Printf("Parsing dynamic dispatch expression...\n")
    expr := &ast.DynamicDispatch{
        Token:    p.curToken, // The '.' token
        Receiver: left,
    }

    // Parse the method name
    p.nextToken()
    fmt.Printf("Parsing method name: %+v\n", p.curToken)
    expr.Method = &ast.ObjectIdentifier{
        Token: p.curToken,
        Value: p.curToken.Literal,
    }

    // Expect '(' to start the arguments list
    if !p.expectAndPeek(lexer.LPAREN) {
        fmt.Printf("Failed to find LPAREN after method name. Current token: %+v, Peek token: %+v\n", p.curToken, p.peekToken)
        return nil
    }
    fmt.Printf("Found LPAREN after method name.\n")

    // Parse the arguments
    fmt.Printf("Parsing arguments...\n")
    expr.Arguments = p.parseExpressionList(lexer.RPAREN)
    fmt.Printf("Parsed arguments: %+v\n", expr.Arguments)

    return expr
}

func (p *Parser) parseExpressionList(end lexer.TokenType) []ast.Expression {
    var list []ast.Expression

    // If the next token is the end token, return an empty list
    if p.peekTokenIs(end) {
        p.nextToken() // Consume the end token
        return list
    }

    // Parse the first expression
    p.nextToken()
    list = append(list, p.ParseExpression(LOWEST))

    // Parse additional expressions (comma-separated)
    for p.peekTokenIs(lexer.COMMA) {
        p.nextToken() // Consume the comma
        p.nextToken()
        list = append(list, p.ParseExpression(LOWEST))
    }

    // Expect the end token
    if !p.expectAndPeek(end) {
        return nil
    }

    return list
}

func (p *Parser) parseWhileExpression() ast.Expression {
    fmt.Printf("Parsing while expression...\n")
    expr := &ast.WhileExpression{
        Token: p.curToken, // The 'while' token
    }

    // Parse the condition
    p.nextToken()
    fmt.Printf("Parsing while condition: %+v\n", p.curToken)
    expr.Condition = p.ParseExpression(LOWEST)

    // Expect 'loop'
    if !p.expectAndPeek(lexer.LOOP) {
        fmt.Printf("Failed to find LOOP after condition. Current token: %+v, Peek token: %+v\n", p.curToken, p.peekToken)
        return nil
    }
    fmt.Printf("Found LOOP after condition.\n")

    // Parse the body
    p.nextToken()
    fmt.Printf("Parsing while body: %+v\n", p.curToken)
    expr.Body = p.ParseExpression(LOWEST)

    // Expect 'pool'
    if !p.expectAndPeek(lexer.POOL) {
        fmt.Printf("Failed to find POOL after body. Current token: %+v, Peek token: %+v\n", p.curToken, p.peekToken)
        return nil
    }
    fmt.Printf("Found POOL after body.\n")

    return expr
}

func (p *Parser) parseBlock() ast.Expression {
    block := &ast.Block{
        Token: p.curToken, // The '{' token
    }

    // Consume the opening '{'
    p.nextToken()

    // Parse expressions until we encounter '}'
    for !p.curTokenIs(lexer.RBRACE) && !p.curTokenIs(lexer.EOF) {
        fmt.Printf("Parsing expression in block: %+v\n", p.curToken)
        expr := p.ParseExpression(LOWEST)
        if expr != nil {
            block.Expressions = append(block.Expressions, expr)
        }

        // If the next token is a semicolon, consume it
        if p.peekTokenIs(lexer.SEMI) {
            p.nextToken() // Consume ';'
        }

        // Move to the next token
        p.nextToken()
    }

    if p.curTokenIs(lexer.SEMI) {
        p.nextToken()
    }

    // Ensure we end with a closing '}'
    if !p.curTokenIs(lexer.RBRACE) {
        p.currentError(lexer.RBRACE)
        return nil
    }

    return block
}
func (p *Parser) parseCaseExpression() ast.Expression {
    expr := &ast.CaseExpression{
        Token: p.curToken, // The 'case' token
    }

    // Parse the expression being matched (e.g., "x")
    p.nextToken()
    if p.curTokenIs(lexer.EOF) || p.curTokenIs(lexer.ERROR) {
        p.currentError(lexer.OBJECTID)
        return nil
    }
    expr.Expr = p.ParseExpression(LOWEST)

    // Expect 'of'
    if !p.expectAndPeek(lexer.OF) {
        fmt.Printf("Failed to find OF after case expression. Current token: %+v, Peek token: %+v\n", p.curToken, p.peekToken)
        return nil
    }

    // Parse branches (e.g., "y : Int => z;")
    for !p.peekTokenIs(lexer.ESAC) {
        branch := &ast.CaseBranch{}

        // Parse the variable name (e.g., "y")
        p.nextToken()
        if !p.curTokenIs(lexer.OBJECTID) {
            fmt.Printf("Expected OBJECTID in case branch. Current token: %+v\n", p.curToken)
            return nil
        }
        branch.Name = &ast.ObjectIdentifier{
            Token: p.curToken,
            Value: p.curToken.Literal,
        }

        // Expect ':'
        if !p.expectAndPeek(lexer.COLON) {
            fmt.Printf("Failed to find COLON after case branch name. Current token: %+v, Peek token: %+v\n", p.curToken, p.peekToken)
            return nil
        }

        // Parse the type (e.g., "Int")
        if !p.expectAndPeek(lexer.TYPEID) {
            fmt.Printf("Failed to find TYPEID after COLON. Current token: %+v, Peek token: %+v\n", p.curToken, p.peekToken)
            return nil
        }
        branch.Type = &ast.TypeIdentifier{
            Token: p.curToken,
            Value: p.curToken.Literal,
        }

        // Expect '=>'
        if !p.expectAndPeek(lexer.DARROW) {
            fmt.Printf("Failed to find DARROW after case branch type. Current token: %+v, Peek token: %+v\n", p.curToken, p.peekToken)
            return nil
        }

        // Parse the branch expression (e.g., "z")
        p.nextToken()
        if p.curTokenIs(lexer.EOF) || p.curTokenIs(lexer.ERROR) {
            p.currentError(lexer.OBJECTID)
            return nil
        }
        branch.Expr = p.ParseExpression(LOWEST)

        // Add the branch to the list
        expr.Cases = append(expr.Cases, branch)

        // If there's another branch (semicolon-separated), continue
        if p.peekTokenIs(lexer.SEMI) {
            p.nextToken() // Consume ';'
        }
    }

    // Expect 'esac'
    if !p.expectAndPeek(lexer.ESAC) {
        fmt.Printf("Failed to find ESAC at the end of case expression. Current token: %+v, Peek token: %+v\n", p.curToken, p.peekToken)
        return nil
    }

    return expr
}

// Update your existing parseNewExpression to handle array types
func (p *Parser) parseNewExpression() ast.Expression {
    fmt.Printf("Parsing new expression...\n")
    expr := &ast.NewExpression{
        Token: p.curToken, // The 'new' token
    }

    // Expect a TYPEID (e.g., "Int" or "Array")
    if !p.expectAndPeek(lexer.TYPEID) {
        fmt.Printf("Failed to find TYPEID after NEW. Current token: %+v, Peek token: %+v\n", p.curToken, p.peekToken)
        return nil
    }
    fmt.Printf("Found TYPEID after NEW: %s\n", p.curToken.Literal)

    // Check if this is an array type (Array[ElementType])
    if p.curToken.Literal == "Array" && p.peekTokenIs(lexer.LBRACKET) {
        // This is an array creation
        arrayLiteral := &ast.ArrayLiteral{Token: p.curToken}
        
        // Parse the array type
        typeExpr := p.parseTypeIdentifier() // This should handle Array[ElementType]
        arrayLiteral.Type = typeExpr.(*ast.ArrayType)
        
        // Expect opening parenthesis for size
        if !p.expectAndPeek(lexer.LPAREN) {
            return nil
        }
        
        // Parse the size expression
        p.nextToken()
        arrayLiteral.Size = p.ParseExpression(LOWEST)
        
        // Expect closing parenthesis
        if !p.expectAndPeek(lexer.RPAREN) {
            return nil
        }
        
        return arrayLiteral
    } else {
        // Regular new expression
        expr.Type = &ast.TypeIdentifier{
            Token: p.curToken,
            Value: p.curToken.Literal,
        }
        return expr
    }
}


func (p *Parser) parseIsVoidExpression() ast.Expression {
    expr := &ast.IsVoidExpression{
        Token: p.curToken, // The 'isvoid' token
    }

    // Parse the expression after 'isvoid'
    p.nextToken()
    fmt.Printf("Parsing expression after ISVOID...\n")
    expr.Expr = p.ParseExpression(LOWEST)

    return expr
}
func (p *Parser) parseLetExpression() ast.Expression {
    fmt.Printf("Parsing let expression...\n")
    expr := &ast.LetExpression{
        Token: p.curToken, // The 'let' token
    }

    // Parse bindings (e.g., "x : Int")
    for {
        fmt.Printf("Parsing binding...\n")
        binding := &ast.Binding{}

        // Parse the variable name (e.g., "x")
        if !p.expectAndPeek(lexer.OBJECTID) {
            fmt.Printf("Failed to find OBJECTID in binding. Current token: %+v, Peek token: %+v\n", p.curToken, p.peekToken)
            return nil
        }
        binding.Name = &ast.ObjectIdentifier{
            Token: p.curToken,
            Value: p.curToken.Literal,
        }
        fmt.Printf("Parsed binding name: %s\n", binding.Name.Value)

        // Expect ':'
        if !p.expectAndPeek(lexer.COLON) {
            fmt.Printf("Failed to find COLON after binding name. Current token: %+v, Peek token: %+v\n", p.curToken, p.peekToken)
            return nil
        }
        fmt.Printf("Found COLON after binding name.\n")

        // Parse the type (e.g., "Int" or "Array[Int]")
        if !p.expectAndPeek(lexer.TYPEID) {
            fmt.Printf("Failed to find TYPEID after COLON. Current token: %+v, Peek token: %+v\n", p.curToken, p.peekToken)
            return nil
        }
        
        // Check if this is a simple type or an array type
        if p.curToken.Literal == "Array" && p.peekTokenIs(lexer.LBRACKET) {
            // Parse array type
            fmt.Printf("Parsing array type...\n")
            arrayType := &ast.ArrayType{Token: p.curToken}
            
            // Move past the '['
            p.nextToken()
            
            // Expect a TYPEID for the element type
            if !p.expectAndPeek(lexer.TYPEID) {
                fmt.Printf("Failed to find element type in array. Current token: %+v, Peek token: %+v\n", p.curToken, p.peekToken)
                return nil
            }
            
            arrayType.ElementType = &ast.TypeIdentifier{
                Token: p.curToken,
                Value: p.curToken.Literal,
            }
            
            // Expect closing bracket
            if !p.expectAndPeek(lexer.RBRACKET) {
                fmt.Printf("Failed to find closing bracket after element type. Current token: %+v, Peek token: %+v\n", p.curToken, p.peekToken)
                return nil
            }
            
            binding.Type = arrayType
            fmt.Printf("Parsed array binding type: Array[%s]\n", arrayType.ElementType.Value)
        } else {
            // Simple type
            binding.Type = &ast.TypeIdentifier{
                Token: p.curToken,
                Value: p.curToken.Literal,
            }
            fmt.Printf("Parsed binding type: %s\n", binding.Type.GetValue())
        }

        // Optional initialization (e.g., "<- 42")
        if p.peekTokenIs(lexer.ASSIGN) {
            fmt.Printf("Found ASSIGN token. Parsing initialization expression...\n")
            p.nextToken() // Consume '<-'
            p.nextToken()
            binding.Init = p.ParseExpression(LOWEST)
            fmt.Printf("Parsed initialization expression: %+v\n", binding.Init)
        } else {
            fmt.Printf("No initialization expression found.\n")
        }

        // Add the binding to the list
        expr.Bindings = append(expr.Bindings, binding)

        // If there's another binding (comma-separated), continue
        if p.peekTokenIs(lexer.COMMA) {
            fmt.Printf("Found COMMA. Parsing next binding...\n")
            p.nextToken() // Consume ','
            continue
        }

        break
    }

    // Expect 'in'
    if !p.expectAndPeek(lexer.IN) {
        fmt.Printf("Failed to find IN after bindings. Current token: %+v, Peek token: %+v\n", p.curToken, p.peekToken)
        return nil
    }
    fmt.Printf("Found IN after bindings.\n")

    // Parse the 'in' expression (e.g., "y")
    p.nextToken()
    fmt.Printf("Parsing 'in' expression...\n")
    expr.In = p.ParseExpression(LOWEST)
    fmt.Printf("Parsed 'in' expression: %+v\n", expr.In)

    return expr
}
// ParseExpression parses an expression using Pratt parsing
func (p *Parser) ParseExpression(precedence int) ast.Expression {

    prefix := p.prefixParseFns[p.curToken.Type]
    if prefix == nil {
        p.noPrefixParseFnError(p.curToken.Type)
        return nil
    }
    leftExp := prefix()
    for precedence < p.peekPrecedence() {
        infix := p.infixParseFns[p.peekToken.Type]
        if infix == nil {
            return leftExp
        }
        p.nextToken()
        leftExp = infix(leftExp)
    }
    return leftExp
}


func (p *Parser) parseIfExpression() ast.Expression {
    expr := &ast.IfExpression{Token: p.curToken}

    // Parse the condition
    p.nextToken() // Move to the condition (e.g., 'x')
    expr.Condition = p.ParseExpression(LOWEST)

    // Expect 'then'
    if !p.expectAndPeek(lexer.THEN) {
        return nil
    }

    // Parse the consequence (e.g., 'y')
    p.nextToken() // Move to the consequence
    expr.Consequence = p.ParseExpression(LOWEST)

    // Check for optional 'else'
    if p.peekTokenIs(lexer.ELSE) {
        p.nextToken() // Consume 'else'
        p.nextToken() // Move to the alternative (e.g., 'z')
        expr.Alternative = p.ParseExpression(LOWEST)
    }

    // Expect 'fi'
    if !p.expectAndPeek(lexer.FI) {
        return nil
    }

    return expr
}
// Parsing Functions for Basic Components
func (p *Parser) parseIntegerLiteral() ast.Expression {
	lit := &ast.IntegerLiteral{Token: p.curToken}

	value, err := strconv.ParseInt(p.curToken.Literal, 0, 64)
	if err != nil {
		msg := fmt.Sprintf("could not parse %q as integer", p.curToken.Literal)
		p.errors = append(p.errors, msg)
		return nil
	}

	lit.Value = value
	return lit
}

func (p *Parser) parseStringLiteral() ast.Expression {
	return &ast.StringLiteral{Token: p.curToken, Value: p.curToken.Literal}
}

func (p *Parser) parseBooleanLiteral() ast.Expression {
	var value bool

	if p.curToken.Literal == "true" {
		value = true
	} else if p.curToken.Literal == "false" {
		value = false
	}

	return &ast.BooleanLiteral{Token: p.curToken, Value: value}
}

func (p *Parser) parseIdentifier() ast.Expression {
    idToken := p.curToken

    // If the next token indicates a feature definition (method/attribute), delegate.
    if p.peekTokenIs(lexer.LPAREN) || p.peekTokenIs(lexer.COLON) {
        return p.parseFeature()
    }

    // If the next token is ASSIGN (i.e., '<-'), then we have a direct assignment.
    if p.peekTokenIs(lexer.ASSIGN) {
        p.nextToken() // Consume the ASSIGN token
        left := &ast.ObjectIdentifier{
            Token: idToken,
            Value: idToken.Literal,
        }
        return p.parseAssignExpression(left)
    }

    // Otherwise, treat it as a regular identifier.
    return &ast.ObjectIdentifier{
        Token: idToken,
        Value: idToken.Literal,
    }
}


func (p *Parser) parseTypeIdentifier() ast.Expression {
    if !p.curTokenIs(lexer.TYPEID) {
        p.currentError(lexer.TYPEID)
        return nil
    }
    
    // Create the base type identifier
    typeIdent := &ast.TypeIdentifier{Token: p.curToken, Value: p.curToken.Literal}
    
    // Check if this is an array type (Array[ElementType])
    if typeIdent.Value == "Array" && p.peekTokenIs(lexer.LBRACKET) {
        // Create an array type node
        arrayType := &ast.ArrayType{Token: p.curToken}
        
        // Consume the '['
        p.nextToken()
        
        // Parse the element type
        p.nextToken()
        if !p.curTokenIs(lexer.TYPEID) {
            p.currentError(lexer.TYPEID)
            return nil
        }
        
        arrayType.ElementType = &ast.TypeIdentifier{
            Token: p.curToken,
            Value: p.curToken.Literal,
        }
        
        // Expect a closing bracket
        if !p.expectAndPeek(lexer.RBRACKET) {
            return nil
        }
        
        return arrayType
    }
    // Return the regular type identifier
    return typeIdent
}

func (p *Parser) parseInfixExpression(left ast.Expression) ast.Expression {
    expr := &ast.InfixExpression{
        Token:    p.curToken,
        Operator: p.curToken.Literal,
        Left:     left,
    }

    precedence := p.curPrecedence()
    p.nextToken()
    expr.Right = p.ParseExpression(precedence)

    return expr
}

func (p *Parser) parseGroupedExpression() ast.Expression {
    fmt.Printf("Parsing grouped expression...\n")

    // Consume the opening '('
    p.nextToken()

    // Parse the expression inside the parentheses
    expr := p.ParseExpression(LOWEST)
    fmt.Printf("Parsed expression inside parentheses: %+v\n", expr)

    // Expect the closing ')'
    if !p.expectAndPeek(lexer.RPAREN) {
        fmt.Printf("Failed to find RPAREN after grouped expression. Current token: %+v, Peek token: %+v\n", p.curToken, p.peekToken)
        return nil
    }
    fmt.Printf("Found RPAREN after grouped expression.\n")

    return expr
}

func (p *Parser) parseSelfExpression() ast.Expression {
    return &ast.ObjectIdentifier{
        Token: p.curToken,
        Value: "self",
    }
}

func (p *Parser) parseNegationExpression() ast.Expression {
    fmt.Printf("Parsing negation expression...\n")
    expr := &ast.UnaryExpression{
        Token: p.curToken, // The '~' token
        Operator: p.curToken.Literal,
    }

    // Parse the expression after '~'
    p.nextToken()
    fmt.Printf("Parsing expression after NEG...\n")
    expr.Expr = p.ParseExpression(PREFIX)

    return expr
}

func (p *Parser) parseNotExpression() ast.Expression {
    fmt.Printf("Parsing negation expression...\n")
    expr := &ast.UnaryExpression{
        Token: p.curToken, // The 'not' token
        Operator: p.curToken.Literal,
    }

    // Parse the expression after '~'
    p.nextToken()
    fmt.Printf("Parsing expression after NEG...\n")
    expr.Expr = p.ParseExpression(PREFIX)

    return expr
}
func (p *Parser) parseStaticDispatch(receiver ast.Expression) ast.Expression {
    fmt.Printf("Parsing static dispatch...\n")
    expr := &ast.StaticDispatch{
        Token:    p.curToken, // The '@' token
        Receiver: receiver,
    }

    // Parse the explicitly specified type after '@'
    if !p.expectAndPeek(lexer.TYPEID) {
        fmt.Printf("Failed to find TYPEID after '@'. Current token: %+v, Peek token: %+v\n", p.curToken, p.peekToken)
        p.currentError(lexer.TYPEID)
        return nil
    }
    fmt.Printf("Parsed TYPEID: %s\n", p.curToken.Literal)
    expr.Type = &ast.TypeIdentifier{
        Token: p.curToken,
        Value: p.curToken.Literal,
    }

    // Expect a DOT before the method name
    if !p.expectAndPeek(lexer.DOT) {
        fmt.Printf("Failed to find DOT after TYPEID. Current token: %+v, Peek token: %+v\n", p.curToken, p.peekToken)
        p.currentError(lexer.DOT)
        return nil
    }
    fmt.Printf("Found DOT after TYPEID.\n")

    // Parse the method name
    if !p.expectAndPeek(lexer.OBJECTID) {
        fmt.Printf("Failed to find OBJECTID after DOT. Current token: %+v, Peek token: %+v\n", p.curToken, p.peekToken)
        p.currentError(lexer.OBJECTID)
        return nil
    }
    fmt.Printf("Parsed METHOD: %s\n", p.curToken.Literal)
    expr.Method = &ast.ObjectIdentifier{
        Token: p.curToken,
        Value: p.curToken.Literal,
    }

    // Parse the argument list
    if !p.expectAndPeek(lexer.LPAREN) {
        fmt.Printf("Failed to find LPAREN after METHOD. Current token: %+v, Peek token: %+v\n", p.curToken, p.peekToken)
        p.currentError(lexer.LPAREN)
        return nil
    }
    fmt.Printf("Parsing argument list...\n")
    expr.Arguments = p.parseExpressionList(lexer.RPAREN)

    return expr
}

func (p *Parser) parseMethodDefinition() ast.Feature {
    fmt.Printf("Parsing method definition...\n")
    method := &ast.Method{
    }

    // Parse the method name
    method.Name = &ast.ObjectIdentifier{
        Token: p.curToken,
        Value: p.curToken.Literal,
    }
    fmt.Printf("Parsed method name: %s\n", method.Name.Value)

    // Expect '(' for the start of the formal parameter list
    if !p.expectAndPeek(lexer.LPAREN) {
        return nil
    }
    fmt.Printf("Found LPAREN.\n")

    // Parse the formal parameters
    for {
        if p.peekTokenIs(lexer.RPAREN) {
            p.nextToken() // Consume ')'
            fmt.Printf("Found RPAREN.\n")
            break
        }

        fmt.Printf("Parsing formal parameter...\n")
        param := &ast.Formal{
            Token: p.peekToken,
        }

        // Expect an identifier for the parameter name
        if !p.expectAndPeek(lexer.OBJECTID) {
            return nil
        }
        param.Name = &ast.ObjectIdentifier{
            Token: p.curToken,
            Value: p.curToken.Literal,
        }
        fmt.Printf("Parsed parameter name: %s\n", param.Name.Value)

        // Expect a colon after the identifier
        if !p.expectAndPeek(lexer.COLON) {
            return nil
        }
        fmt.Printf("Found COLON.\n")

        // Parse the parameter type
        if !p.expectAndPeek(lexer.TYPEID) {
            return nil
        }
        param.Type = &ast.TypeIdentifier{
            Token: p.curToken,
            Value: p.curToken.Literal,
        }
        fmt.Printf("Parsed parameter type: %s\n", param.Type.Value)

        // Add the parameter to the list
        method.Formals = append(method.Formals, param)

        // Check if there are more parameters or if we’ve reached the ')'
        if p.peekTokenIs(lexer.COMMA) {
            p.nextToken() // Consume the comma
            fmt.Printf("Found COMMA.\n")
        } else if !p.peekTokenIs(lexer.RPAREN) {
            p.currentError(lexer.RPAREN)
            return nil
        }
    }

    // Expect ':' for the return type
    if !p.expectAndPeek(lexer.COLON) {
        return nil
    }
    fmt.Printf("Found COLON for return type.\n")

    // Parse the return type
    if !p.expectAndPeek(lexer.TYPEID) {
        return nil
    }
    // do not allow Array as Return type
    if p.curToken.Literal == "Array" {
        p.errors = append(p.errors, "Array is not allowed as return type")
        return nil
    }
    method.Return = &ast.TypeIdentifier{
        Token: p.curToken,
        Value: p.curToken.Literal,
    }
    fmt.Printf("Parsed return type: %s\n", method.Return.Value)

    // Expect '{' for the start of the method body
    if !p.expectAndPeek(lexer.LBRACE) {
        return nil
    }
    fmt.Printf("Found LBRACE.\n")

    // Parse the method body
    p.nextToken()
    fmt.Printf("Parsing method body...\n")
    method.BodyExpr = p.ParseExpression(LOWEST)

    if p.peekTokenIs(lexer.SEMI) {
        p.nextToken()
    }

    // Expect '}' for the end of the method body
    if !p.expectAndPeek(lexer.RBRACE) {
        return nil
    }
    fmt.Printf("Found RBRACE.\n")

    return method
}

func (p *Parser) parseFeature() ast.Expression {
    // Check if the next token is '(', indicating a method definition
    if p.peekTokenIs(lexer.LPAREN) {
        return p.parseMethodDefinition()
    }
    

    // Otherwise, it's an attribute definition
    return p.ParseAttribute()
}

// Helper Functions
func (p *Parser) noPrefixParseFnError(t lexer.TokenType) {
	msg := fmt.Sprintf("no prefix parse function for %s found", t)
	p.errors = append(p.errors, msg)
}

func (p *Parser) peekPrecedence() int {
	if p.peekToken.Type == lexer.ERROR {
		return LOWEST
	}
	if p, ok := precedences[p.peekToken.Type]; ok {
		return p
	}
	return LOWEST
}

func (p *Parser) curPrecedence() int {
	if p.curToken.Type == lexer.ERROR {
		return LOWEST
	}
	if p, ok := precedences[p.curToken.Type]; ok {
		return p
	}
	return LOWEST
}

// Constants for operator precedence
const (
    LOWEST      = iota
    EQUALS      // =
    LESSGREATER // < or <=
    SUM         // + or -
    PRODUCT     // * or /
    ANDOR       // & or |
    CALL        // myfunction(x)
    DOT         // expr.method
    AT          // Static dispatch (@)
    INDEX       // Array indexing (array[index])
    PREFIX      // -x or ~x or isvoid x
    ASSIGN      // <- (lowest precedence)
)

var precedences = map[lexer.TokenType]int{
    lexer.EQ:       EQUALS,
    lexer.LT:       LESSGREATER,
    lexer.LE:       LESSGREATER,
    lexer.PLUS:     SUM,
    lexer.MINUS:    SUM,
    lexer.TIMES:    PRODUCT,
    lexer.DIVIDE:   PRODUCT,
    lexer.AND:      ANDOR,    // &
    lexer.OR:       ANDOR,    // |
    lexer.DOT:      DOT,      // .
    lexer.AT:       AT,       // @ (Static dispatch)
    lexer.LBRACKET: INDEX,    // [ (Array indexing)
    lexer.LPAREN:   CALL,     // (
    lexer.ASSIGN:   ASSIGN,   // <-
    lexer.NEG:      PREFIX,   // Unary negation (~)
}

var PredefinedClasses = []*ast.Class{
    // Object Class
    {
        Token: lexer.Token{Type: lexer.CLASS, Literal: "class"},
        Name: &ast.TypeIdentifier{
            Token: lexer.Token{Type: lexer.TYPEID, Literal: "Object"},
            Value: "Object",
        },
        Features: []ast.Feature{
            &ast.Method{
                Name: &ast.ObjectIdentifier{
                    Token: lexer.Token{Type: lexer.OBJECTID, Literal: "abort"},
                    Value: "abort",
                },
                Formals: []*ast.Formal{},
                Return: &ast.TypeIdentifier{
                    Token: lexer.Token{Type: lexer.TYPEID, Literal: "Object"},
                    Value: "Object",
                },
                BodyExpr: nil, // Built-in method; no BodyExpr
            },
            &ast.Method{
                Name: &ast.ObjectIdentifier{
                    Token: lexer.Token{Type: lexer.OBJECTID, Literal: "type_name"},
                    Value: "type_name",
                },
                Formals: []*ast.Formal{},
                Return: &ast.TypeIdentifier{
                    Token: lexer.Token{Type: lexer.TYPEID, Literal: "String"},
                    Value: "String",
                },
                BodyExpr: nil, // Built-in method; no BodyExpr
            },
            &ast.Method{
                Name: &ast.ObjectIdentifier{
                    Token: lexer.Token{Type: lexer.OBJECTID, Literal: "copy"},
                    Value: "copy",
                },
                Formals: []*ast.Formal{},
                Return: &ast.TypeIdentifier{
                    Token: lexer.Token{Type: lexer.TYPEID, Literal: "SELF_TYPE"},
                    Value: "SELF_TYPE",
                },
                BodyExpr: nil, // Built-in method; no BodyExpr
            },
        },
    },

    // IO Class
    {
        Token: lexer.Token{Type: lexer.CLASS, Literal: "class"},
        Name: &ast.TypeIdentifier{
            Token: lexer.Token{Type: lexer.TYPEID, Literal: "IO"},
            Value: "IO",
        },
        Parent: &ast.TypeIdentifier{
            Token: lexer.Token{Type: lexer.TYPEID, Literal: "Object"},
            Value: "Object",
        },
        Features: []ast.Feature{
            &ast.Method{
                Name: &ast.ObjectIdentifier{
                    Token: lexer.Token{Type: lexer.OBJECTID, Literal: "out_string"},
                    Value: "out_string",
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
                    Token: lexer.Token{Type: lexer.TYPEID, Literal: "SELF_TYPE"},
                    Value: "SELF_TYPE",
                },
                BodyExpr: nil, // Built-in method; no BodyExpr
            },
            &ast.Method{
                Name: &ast.ObjectIdentifier{
                    Token: lexer.Token{Type: lexer.OBJECTID, Literal: "out_int"},
                    Value: "out_int",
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
                },
                Return: &ast.TypeIdentifier{
                    Token: lexer.Token{Type: lexer.TYPEID, Literal: "SELF_TYPE"},
                    Value: "SELF_TYPE",
                },
                BodyExpr: nil, // Built-in method; no BodyExpr
            },
            &ast.Method{
                Name: &ast.ObjectIdentifier{
                    Token: lexer.Token{Type: lexer.OBJECTID, Literal: "in_string"},
                    Value: "in_string",
                },
                Formals: []*ast.Formal{},
                Return: &ast.TypeIdentifier{
                    Token: lexer.Token{Type: lexer.TYPEID, Literal: "String"},
                    Value: "String",
                },
                BodyExpr: nil, // Built-in method; no BodyExpr
            },
            &ast.Method{
                Name: &ast.ObjectIdentifier{
                    Token: lexer.Token{Type: lexer.OBJECTID, Literal: "in_int"},
                    Value: "in_int",
                },
                Formals: []*ast.Formal{},
                Return: &ast.TypeIdentifier{
                    Token: lexer.Token{Type: lexer.TYPEID, Literal: "Int"},
                    Value: "Int",
                },
                BodyExpr: nil, // Built-in method; no BodyExpr
            },
        },
    },

    // Int Class
    {
        Token: lexer.Token{Type: lexer.CLASS, Literal: "class"},
        Name: &ast.TypeIdentifier{
            Token: lexer.Token{Type: lexer.TYPEID, Literal: "Int"},
            Value: "Int",
        },
        Parent: &ast.TypeIdentifier{
            Token: lexer.Token{Type: lexer.TYPEID, Literal: "Object"},
            Value: "Object",
        },
        Features: []ast.Feature{}, // No methods
    },

    // String Class
    {
        Token: lexer.Token{Type: lexer.CLASS, Literal: "class"},
        Name: &ast.TypeIdentifier{
            Token: lexer.Token{Type: lexer.TYPEID, Literal: "String"},
            Value: "String",
        },
        Parent: &ast.TypeIdentifier{
            Token: lexer.Token{Type: lexer.TYPEID, Literal: "Object"},
            Value: "Object",
        },
        Features: []ast.Feature{
            &ast.Method{
                Name: &ast.ObjectIdentifier{
                    Token: lexer.Token{Type: lexer.OBJECTID, Literal: "length"},
                    Value: "length",
                },
                Formals: []*ast.Formal{},
                Return: &ast.TypeIdentifier{
                    Token: lexer.Token{Type: lexer.TYPEID, Literal: "Int"},
                    Value: "Int",
                },
                BodyExpr: nil, // Built-in method; no body
            },
            &ast.Method{
                Name: &ast.ObjectIdentifier{
                    Token: lexer.Token{Type: lexer.OBJECTID, Literal: "concat"},
                    Value: "concat",
                },
                Formals: []*ast.Formal{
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
                    },
                },
                Return: &ast.TypeIdentifier{
                    Token: lexer.Token{Type: lexer.TYPEID, Literal: "String"},
                    Value: "String",
                },
                BodyExpr: nil, // Built-in method; no body
            },
            &ast.Method{
                Name: &ast.ObjectIdentifier{
                    Token: lexer.Token{Type: lexer.OBJECTID, Literal: "substr"},
                    Value: "substr",
                },
                Formals: []*ast.Formal{
                    {
                        Token: lexer.Token{Type: lexer.OBJECTID, Literal: "i"},
                        Name: &ast.ObjectIdentifier{
                            Token: lexer.Token{Type: lexer.OBJECTID, Literal: "i"},
                            Value: "i",
                        },
                        Type: &ast.TypeIdentifier{
                            Token: lexer.Token{Type: lexer.TYPEID, Literal: "Int"},
                            Value: "Int",
                        },
                    },
                    {
                        Token: lexer.Token{Type: lexer.OBJECTID, Literal: "l"},
                        Name: &ast.ObjectIdentifier{
                            Token: lexer.Token{Type: lexer.OBJECTID, Literal: "l"},
                            Value: "l",
                        },
                        Type: &ast.TypeIdentifier{
                            Token: lexer.Token{Type: lexer.TYPEID, Literal: "Int"},
                            Value: "Int",
                        },
                    },
                },
                Return: &ast.TypeIdentifier{
                    Token: lexer.Token{Type: lexer.TYPEID, Literal: "String"},
                    Value: "String",
                },
                BodyExpr: nil, // Built-in method; no body
            },
        },
    },

    // Bool Class
    {
        Token: lexer.Token{Type: lexer.CLASS, Literal: "class"},
        Name: &ast.TypeIdentifier{
            Token: lexer.Token{Type: lexer.TYPEID, Literal: "Bool"},
            Value: "Bool",
        },
        Parent: &ast.TypeIdentifier{
            Token: lexer.Token{Type: lexer.TYPEID, Literal: "Object"},
            Value: "Object",
        },
        Features: []ast.Feature{}, // No methods
    },
}


// ParseArrayType parses an array type like "Array[Int]"
func (p *Parser) ParseArrayType() *ast.ArrayType {
    arrayType := &ast.ArrayType{Token: p.curToken}
    
    // Expect a left bracket after "Array"
    if !p.expectAndPeek(lexer.LBRACKET) {
        return nil
    }
    
    // Parse the element type
    p.nextToken()
    if !p.curTokenIs(lexer.TYPEID) {
        p.currentError(lexer.TYPEID)
        return nil
    }
    
    arrayType.ElementType = &ast.TypeIdentifier{
        Token: p.curToken,
        Value: p.curToken.Literal,
    }
    
    // Expect a right bracket after the element type
    if !p.expectAndPeek(lexer.RBRACKET) {
        return nil
    }
    
    return arrayType
}


// Parse array literal expressions
func (p *Parser) ParseArrayLiteral() ast.Expression {
    // "new" token already consumed
    arrayLiteral := &ast.ArrayLiteral{Token: p.curToken}
    
    // Expect "Array" type identifier
    if !p.expectAndPeek(lexer.TYPEID) || p.curToken.Literal != "Array" {
        p.currentError(lexer.TYPEID)
        return nil
    }
    
    // Parse the array type
    arrayLiteral.Type = p.ParseArrayType()
    
    // Expect an opening parenthesis
    if !p.expectAndPeek(lexer.LPAREN) {
        return nil
    }
    
    // Parse the size expression
    p.nextToken()
    arrayLiteral.Size = p.ParseExpression(LOWEST)
    
    // Expect a closing parenthesis
    if !p.expectAndPeek(lexer.RPAREN) {
        return nil
    }
    
    return arrayLiteral
}

func (p *Parser) ParseArrayAccess(array ast.Expression) ast.Expression {
    accessExpr := &ast.ArrayAccess{
        Token: p.curToken, // The '[' token
        Array: array,
    }
    
    // Move past the '['
    p.nextToken()
    
    // Parse the index expression
    accessExpr.Index = p.ParseExpression(LOWEST)
    
    // Expect a closing bracket
    if !p.expectAndPeek(lexer.RBRACKET) {
        return nil
    }
    
    return accessExpr
}