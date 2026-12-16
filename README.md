# cool-compiler

A compiler for [Cool](https://theory.stanford.edu/~aiken/software/cool/cool-manual.pdf), the Classroom Object-Oriented Language, written in Go. It compiles Cool to LLVM IR, then to a native executable with clang. It also supports arrays, as an extension.

```sh
go build -o coolc ./cmd/coolc
./coolc testdata/run/hello.cl && ./testdata/run/hello   # needs clang 15 or later
./coolc -S testdata/run/hello.cl                         # write LLVM IR only
```

```cool
class Main inherits IO {
  main() : Object { out_string("Hello, World!\n") };
};
```

## What it supports

The whole language of the Cool manual:

- classes, single inheritance, attributes with initializers, method overriding
- dynamic dispatch, static dispatch (`e@T.m()`), `SELF_TYPE`, `new SELF_TYPE`
- `let`, `case`, `if`, `while`, blocks, `isvoid`, arithmetic, comparison, `not`
- the basic classes `Object`, `IO`, `Int`, `String`, `Bool` with all their methods
- the full type checker, with an error message and a line number for each mistake
- runtime errors with a line number: dispatch to void, case on void, no matching case branch, division by zero, `substr` out of range

Extension: arrays.

```cool
let a : Array[Int] <- new Array[Int](10) in {
  a[0] <- 42;
  out_int(a[0] + a.length());
}
```

`Array[T]` works for any element type, including nested arrays. Elements start with the default value of `T`. An index outside the array stops the program with an error.

## How it works

| Phase | Package | What it does |
|---|---|---|
| Lexer | `lexer` | Tokens, nested comments, string escapes, lexical errors (manual §10) |
| Parser | `parser` | Recursive descent, one function per precedence level (§11) |
| Type checker | `semant` | Class hierarchy, inheritance rules, type rules with `SELF_TYPE` and joins (§12). It records the static type of each expression. |
| Code generator | `codegen` | LLVM IR. Each object points to a class descriptor with its method table. `Int` and `Bool` stay unboxed until they flow into an `Object` slot. |
| Runtime | `rt/c/runtime.c` | Built-in methods, allocation, boxing, runtime errors (about 220 lines of C) |

There is no garbage collector: memory is freed when the program exits.

## Tests

```sh
go test ./...
```

- `testdata/run`: Cool programs, each with its expected output. The test compiles each program with clang, runs it, and compares the output and the exit code. These tests are skipped if clang is not installed.
- `testdata/errors`: invalid programs, each with the errors it must produce, and their line numbers.
- Unit tests for the lexer, and for the parser against the precedence table of the manual.

Tested with clang 16 on Linux.
