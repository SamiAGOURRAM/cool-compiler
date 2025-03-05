package codegen_test

import (
	"fmt"
	"strings"
	"testing"

	"compilerProject/codegen"
	"compilerProject/lexer"
	"compilerProject/parser"
	"compilerProject/semant"
)

func TestCodegenMainEntry(t *testing.T) {
	source := `
	class Main {
    io : IO <- new IO;
   factorial(n : Int) : Int {
      if n <= 1 then 1 else n * self.factorial(n-1) fi;
   };
   
   main() : Int {
      {
         let 
             i : Int <- 0
         in {
            io.out_string("Factorial Calculator\n");
            while i <= 10 loop {
               io.out_int(self.factorial(i));
               i <- i + 1;
            } pool;
            0;
         };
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
	fmt.Println(irStr)
    
}


