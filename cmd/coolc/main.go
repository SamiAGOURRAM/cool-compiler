// Command coolc compiles Cool programs.
//
//	coolc [-o program] [-O] file.cl ...     build an executable (needs clang)
//	coolc -S [-o program.ll] file.cl ...     write LLVM IR only
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/SamiAGOURRAM/cool-compiler/compiler"
)

func main() {
	out := flag.String("o", "", "output file (default: the first input's name)")
	emitIR := flag.Bool("S", false, "write LLVM IR instead of an executable")
	optimize := flag.Bool("O", false, "optimize (clang -O2)")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: coolc [-S] [-O] [-o output] file.cl ...")
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() == 0 {
		flag.Usage()
		os.Exit(2)
	}

	var files []compiler.Source
	for _, name := range flag.Args() {
		text, err := os.ReadFile(name)
		if err != nil {
			fail(err)
		}
		files = append(files, compiler.Source{Name: name, Text: string(text)})
	}
	ir, errs := compiler.CompileIR(files)
	if len(errs) > 0 {
		for _, e := range errs {
			fmt.Fprintln(os.Stderr, e)
		}
		fmt.Fprintf(os.Stderr, "compilation failed: %d error(s)\n", len(errs))
		os.Exit(1)
	}

	base := strings.TrimSuffix(flag.Arg(0), filepath.Ext(flag.Arg(0)))
	if *emitIR {
		if *out == "" {
			*out = base + ".ll"
		}
		if err := os.WriteFile(*out, []byte(ir), 0o644); err != nil {
			fail(err)
		}
		return
	}
	if *out == "" {
		*out = base
		if runtime.GOOS == "windows" {
			*out += ".exe"
		}
	}
	if err := compiler.Build(ir, *out, *optimize); err != nil {
		fail(err)
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "coolc:", err)
	os.Exit(1)
}
