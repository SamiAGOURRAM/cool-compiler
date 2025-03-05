package main

import (
	"compilerProject/codegen"
	"compilerProject/lexer"
	"compilerProject/parser"
	"compilerProject/semant"
	"fmt"
	"io/ioutil"
	"log"
	"strings"
)

func main() {
	// Define command-line flags.
	// Hard-coded input and output.
	// TODO: You can get this as a flag instead.
	inputFile := "myprogram.cl"
	outputFile := "myprogram.ll"

	// 1. Read the COOL source file.
	src, err := ioutil.ReadFile(inputFile)
	if err != nil {
		log.Fatalf("Error reading input file %s: %v", inputFile, err)
	}
	// Lex and parse the source code.
	l := lexer.NewLexer(strings.NewReader(string(src)))
	p := parser.New(l)
	prog := p.ParseProgram()
	if len(p.Errors()) > 0 {
		for _, err := range p.Errors() {
			fmt.Println("Parser error:", err)
		}
		log.Fatal("Parsing failed.")
	}

	// Perform semantic analysis.
	sa := semant.NewSemanticAnalyser()
	sa.Analyze(prog)
	if len(sa.Errors()) > 0 {
		for _, err := range sa.Errors() {
			fmt.Println("Semantic error:", err)
		}
		log.Fatal("Semantic analysis failed.")
	}

	// Generate LLVM IR.
	ctx := codegen.NewCodegenContext(sa)
	ctx.GenProgram(prog) // This populates ctx.Module with the IR.

	// 5. Write the LLVM IR to a file.
	llvmIR := ctx.Module.String()
	err = ioutil.WriteFile(outputFile, []byte(llvmIR), 0644)
	if err != nil {
		log.Fatalf("Error writing LLVM IR to file: %v", err)
	}

	fmt.Printf("LLVM IR generated in %s\n", outputFile)
	// TODO: You can run this yoursef after checking for the platform.
	// You can check if you're running on windows or not.
	fmt.Println("Now run: clang", outputFile, "-o program -fuse-ld=lld -target x86_64-pc-windows-gnu")

}
