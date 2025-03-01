package codegen_test

import (
	"strings"
	"testing"

	"compilerProject/codegen"
	"compilerProject/lexer"
	"compilerProject/parser"
	"compilerProject/semant"
)

func TestCodegenMainEntry(t *testing.T) {
	source := `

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

    main() : Int {
    {
    case x of
    b : B => {
    0
    }
esac;
0
}
    };
};
`
	// 1. Lexing
	l := lexer.NewLexer(strings.NewReader(source))
	// 2. Parsing
	p := parser.New(l)
	program := p.ParseProgram()
	// 3. Semantic Analysis
	sa := semant.NewSemanticAnalyser()
	sa.Analyze(program)
	// Semantic analysis should have confirmed the presence of a Main class with a main method.
	if len(sa.Errors()) > 0 {
        t.Error("Semantic analysis failed:\n", sa.Errors())
    }
	// 4. Code Generation
	cg := codegen.NewCodegenContext(sa)
	// Generate the program's LLVM IR.
	cg.GenProgram(program)
	
	irStr := cg.Module.String()
	// Check that the generated IR contains a call to Main.main.
    t.Error(irStr)
	if !strings.Contains(irStr, "call i32 @Main.main(") {
		t.Error("Generated IR does not call Main.main:\n", irStr)
	}
}


