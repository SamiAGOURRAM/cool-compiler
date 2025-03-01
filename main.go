package main

import (
	"fmt"
	"io/ioutil"
	"log"
	"strings"

	// "os"
	// "os/exec"

	"compilerProject/codegen"
	"compilerProject/lexer"
	"compilerProject/parser"
	"compilerProject/semant"
)

func main() {
	// Define command-line flags.
	// Hard-coded input and output.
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
	fmt.Println("Now run: clang", outputFile, "-o program")

	// Optionally, you can invoke clang to compile the LLVM IR to an executable.
	// For example:
	// cmd := exec.Command("clang", *outputFile, "-o", "program")
	// cmd.Stdout = os.Stdout
	// cmd.Stderr = os.Stderr
	// if err := cmd.Run(); err != nil {
	//     log.Fatalf("Error invoking clang: %v", err)
	// }
	// fmt.Println("Executable generated: program")
}
