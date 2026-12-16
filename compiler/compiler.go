// Package compiler runs the compiler phases: parse, check, generate LLVM
// IR, and build an executable with clang.
package compiler

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/SamiAGOURRAM/cool-compiler/ast"
	"github.com/SamiAGOURRAM/cool-compiler/codegen"
	"github.com/SamiAGOURRAM/cool-compiler/parser"
	"github.com/SamiAGOURRAM/cool-compiler/rt"
	"github.com/SamiAGOURRAM/cool-compiler/semant"
)

// Source is one input file.
type Source struct {
	Name string
	Text string
}

// CompileIR returns the LLVM IR of a program made of the given files, or
// the errors found. Parsing stops at the first syntax error of each file.
func CompileIR(files []Source) (string, []error) {
	prog := &ast.Program{}
	var errs []error
	for _, f := range files {
		classes, err := parser.Parse(f.Name, f.Text)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		prog.Classes = append(prog.Classes, classes...)
	}
	if len(errs) > 0 {
		return "", errs
	}
	table, errs := semant.Check(prog)
	if len(errs) > 0 {
		return "", errs
	}
	return codegen.Generate(table), nil
}

// Clang returns the clang command to use: $CLANG, or clang on the PATH.
func Clang() (string, error) {
	if c := os.Getenv("CLANG"); c != "" {
		return c, nil
	}
	return exec.LookPath("clang")
}

// Build compiles LLVM IR and the runtime to an executable at out.
func Build(ir, out string, optimize bool) error {
	clang, err := Clang()
	if err != nil {
		return errors.New("clang not found: install clang 15 or later, or set CLANG")
	}
	dir, err := os.MkdirTemp("", "coolc-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	irFile, rtFile := filepath.Join(dir, "program.ll"), filepath.Join(dir, "runtime.c")
	if err := os.WriteFile(irFile, []byte(ir), 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(rtFile, []byte(rt.Source), 0o644); err != nil {
		return err
	}
	opt := "-O0"
	if optimize {
		opt = "-O2"
	}
	cmd := exec.Command(clang, opt, "-Wno-override-module", irFile, rtFile, "-o", out)
	if msg, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("clang failed: %v\n%s", err, msg)
	}
	return nil
}
