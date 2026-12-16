package compiler

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// TestRun compiles each program in testdata/run, runs it and compares its
// output with the .out file (stdin from the .in file, if any).
// A program can state an expected failure in comments:
//
//	-- expect-exit: 1
//	-- expect-stderr: division by zero
func TestRun(t *testing.T) {
	if _, err := Clang(); err != nil {
		t.Skip("clang not found; set CLANG to run the end-to-end tests")
	}
	files, _ := filepath.Glob("../testdata/run/*.cl")
	if len(files) == 0 {
		t.Fatal("no test programs")
	}
	bin := t.TempDir()
	for _, file := range files {
		name := strings.TrimSuffix(filepath.Base(file), ".cl")
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			src, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			ir, errs := CompileIR([]Source{{Name: filepath.Base(file), Text: string(src)}})
			if len(errs) > 0 {
				t.Fatalf("compile: %v", errs)
			}
			exe := filepath.Join(bin, name)
			if err := Build(ir, exe, false); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command(exe)
			if in, err := os.ReadFile(strings.TrimSuffix(file, ".cl") + ".in"); err == nil {
				cmd.Stdin = bytes.NewReader(in)
			}
			var stdout, stderr bytes.Buffer
			cmd.Stdout, cmd.Stderr = &stdout, &stderr
			err = cmd.Run()
			exit := 0
			var ee *exec.ExitError
			if errors.As(err, &ee) {
				exit = ee.ExitCode()
			} else if err != nil {
				t.Fatal(err)
			}

			wantExit := 0
			if m := regexp.MustCompile(`-- expect-exit: (\d+)`).FindSubmatch(src); m != nil {
				wantExit, _ = strconv.Atoi(string(m[1]))
			}
			if exit != wantExit {
				t.Errorf("exit code %d, want %d; stderr: %s", exit, wantExit, stderr.String())
			}
			for _, m := range regexp.MustCompile(`-- expect-stderr: (.*)`).FindAllSubmatch(src, -1) {
				if want := strings.TrimSpace(string(m[1])); !strings.Contains(stderr.String(), want) {
					t.Errorf("stderr %q does not contain %q", stderr.String(), want)
				}
			}
			want, err := os.ReadFile(strings.TrimSuffix(file, ".cl") + ".out")
			if err != nil {
				t.Fatal(err)
			}
			if got := stdout.String(); got != string(want) {
				t.Errorf("output:\n%s\nwant:\n%s", got, want)
			}
		})
	}
}

// A program can span several files.
func TestSeveralFiles(t *testing.T) {
	_, errs := CompileIR([]Source{
		{Name: "a.cl", Text: "class A { f() : Int { 1 }; };"},
		{Name: "main.cl", Text: "class Main { main() : Int { (new A).f() }; };"},
	})
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	_, errs = CompileIR([]Source{
		{Name: "a.cl", Text: "class A { f() : Int { 1 }; };"},
		{Name: "main.cl", Text: "class Main { main() : Int { (new B).f() }; };"},
	})
	// One mistake, one message: no cascade from the unknown class.
	if len(errs) != 1 || errs[0].Error() != "main.cl:1: new of undefined class B" {
		t.Fatalf("errors: %v", errs)
	}
}

// TestErrors checks that each program in testdata/errors is rejected with
// the errors its comments state:
//
//	-- error: 12: cannot assign
func TestErrors(t *testing.T) {
	files, _ := filepath.Glob("../testdata/errors/*.cl")
	if len(files) == 0 {
		t.Fatal("no error programs")
	}
	for _, file := range files {
		name := filepath.Base(file)
		t.Run(strings.TrimSuffix(name, ".cl"), func(t *testing.T) {
			src, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			_, errs := CompileIR([]Source{{Name: name, Text: string(src)}})
			var got []string
			for _, e := range errs {
				got = append(got, e.Error())
			}
			wants := regexp.MustCompile(`-- error: (\d+): (.*)`).FindAllSubmatch(src, -1)
			if len(wants) == 0 {
				t.Fatal("the file states no expected error")
			}
			for _, w := range wants {
				prefix := name + ":" + string(w[1]) + ": "
				found := false
				for _, g := range got {
					if strings.HasPrefix(g, prefix) && strings.Contains(g, strings.TrimSpace(string(w[2]))) {
						found = true
					}
				}
				if !found {
					t.Errorf("missing error %s%s\ngot:\n%s", prefix, w[2], strings.Join(got, "\n"))
				}
			}
			if len(got) != len(wants) {
				t.Errorf("%d errors, want %d:\n%s", len(got), len(wants), strings.Join(got, "\n"))
			}
		})
	}
}
