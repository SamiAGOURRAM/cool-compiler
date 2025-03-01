# COOL Compiler

This project is a complete implementation of a compiler for the COOL language (Classroom Object-Oriented Language). I wrote the compiler in Go and use the [llir/llvm](https://github.com/llir/llvm) bindings to generate LLVM IR. The produced LLVM IR can be compiled into a binary using Clang and LLD.

## Overview

I follow a standard multi-phase compilation pipeline:

1. **Lexical Analysis & Parsing**  
   I read a `.cl` source file and build an Abstract Syntax Tree (AST) using a custom lexer and parser.

2. **Semantic Analysis**  
   The AST is type-checked and annotated. This phase performs:
   - **Symbol Table Construction:** Building object and method environments for every class.
   - **Inheritance Resolution:** Building a class hierarchy (with cycle detection) and verifying correct inheritance (e.g. disallowing inheritance from base classes like Int, Bool, or String).
   - **Type Checking:** Ensuring that every expression adheres to COOL’s static typing rules.
   - **Boxing and Unboxing:** Handling conversions between COOL object types and LLVM primitive types by appropriately boxing and unboxing values.

3. **Code Generation**  
   Once the AST is fully type-checked, I translate it into LLVM IR. Key aspects include:
   - Mapping COOL classes to LLVM struct types with field 0 reserved for a vtable pointer.
   - Generating global vtables and constructor functions.
   - Implementing dynamic and static method dispatch with careful boxing/unboxing.
   - Emitting code for control-flow constructs (if, while, case) and ensuring that every basic block is terminated.
   - **Division by Zero Detection:** I detect division by zero at code-generation time. Although I currently abort execution when a division by zero is detected, a planned improvement is to print a descriptive runtime error message.
   - **Boxing/Unboxing:** Every COOL value is represented uniformly as a boxed object, and I use helper functions to box and unbox values only at the necessary boundaries.

4. **LLVM IR Compilation**  
   The generated LLVM IR is written to an output file (e.g., `myprogram.ll`) and compiled into an executable binary using Clang:
   ```
   clang -v myprogram.ll -o output -fuse-ld=lld -target x86_64-pc-windows-gnu
   ```
   Some of the generated functions interoperate with C (for example, I/O functions), so the IR is designed for compatibility with external runtimes.

## Detailed Architecture and Strategies

### AST and Parsing

- **AST Structure:**  
  I build the AST from tokens produced by a custom lexer. Each syntactic construct (class, method, attribute, and expressions such as `if`, `while`, `let`, `case`) is represented by a dedicated AST node.
- **Direct Assignment:**  
  The parser supports both explicit declarations (e.g., `x : Int <- 0`) and direct assignments (e.g., `x <- 0;`). The parser decides which construct to use based on the upcoming tokens.

### Semantic Analysis

- **Symbol Table Construction:**  
  I build a global symbol table that maps variable names (including attributes and the implicit `self`) to their type and storage information, and method names to their signatures.
- **Inheritance Resolution:**  
  I construct the class hierarchy and perform cyclic inheritance detection. If a class tries to inherit from a non-existent or disallowed class, I report an error and substitute with `Object`.
- **Type Checking:**  
  Functions such as `getExpressionType` verify that all expressions conform to COOL’s type rules.  
  - **Boxing and Unboxing:** I use helper functions to box primitive values (like Int, Bool, and String) into objects and unbox them as needed when performing arithmetic or logical operations.
  - **Semicolon Convention:** Every expression in a block (except the last one) must end with a semicolon; the final expression is the block’s value.

### Code Generation

- **LLVM Type Construction:**  
  I map COOL classes to LLVM struct types. Each struct has a vtable pointer (field 0) and subsequent fields for attributes (including inherited ones).
- **Vtables and Constructors:**  
  - **Vtable Generation:** Global vtables are built dynamically based on the methods defined in each class.
  - **Constructor Generation:** For each class, I generate a constructor (e.g., `<Class>.init`) that initializes the object’s vtable pointer and attributes. Importantly, I do not store class attributes permanently in the symbol table; instead, I compute their addresses on demand from the `%self` pointer.
- **Method Dispatch:**  
  - **Dynamic Dispatch:** I perform vtable lookups by extracting the vtable pointer from the object and computing the method index via the symbol table and inheritance hierarchy, then making an indirect call.
  - **Static Dispatch:** I force the use of a specific type’s method by casting the receiver and performing a similar lookup.
- **Control-Flow Constructs:**  
  - **If-Expressions:** I generate separate basic blocks for the "then" and "else" branches and merge them with a phi node.
  - **While-Loops:** I create blocks for the condition, loop body, and exit. The while loop returns a void object.
  - **Case Expressions:** I evaluate the scrutinee and, for each branch, test its type (using an `instance_of` function) and then execute the branch body.
- **Division by Zero Detection:**  
  Before performing division, I compare the denominator to zero and branch to an error block if needed. Currently, I abort execution if division by zero is detected, but I plan to improve this by printing a runtime error message.
- **Boxing/Unboxing:**  
  All COOL values are uniformly represented as boxed objects in LLVM IR. I use helper functions to box or unbox values only at the boundaries (for arithmetic, logical operations, and I/O).

### Built-In Methods (Runtime)

I provide built-in implementations for many standard methods:

- **Object:**  
  - `abort() : Object` – Halts execution with an unreachable instruction.
  - `type_name() : String` – Returns a string literal representing the class name.
  - `copy() : SELF_TYPE` – Returns `self` (a shallow copy).
- **IO:**  
  - `out_string(x : String) : SELF_TYPE` – Uses C’s `printf` to print a string and returns `self`.
  - `out_int(x : Int) : SELF_TYPE` – Uses `printf` to print an integer and returns `self`.
  - `in_string() : String` and `in_int() : Int` – Currently stubs that return an empty string or 0.
- **Arithmetic and Logical Operations:**  
  Operations such as addition, subtraction, and logical NOT unbox the operands, perform the operation, and then box the result.

## Extensions

I have also implemented preliminary support for two extensions:

- **Arrays:**  
  I have implemented the array syntax and semantics up to the semantic analysis phase. Arrays are parsed, type-checked, and represented in the AST. However, I have not yet generated LLVM IR code for arrays. This is a planned improvement that I intend to work on next.

- **Imports:**  
  I have added support for imports in COOL. The compiler now recognizes import statements and processes them during semantic analysis. Generating LLVM IR for imported modules is still pending and will be added in a future iteration.

## Running the Compiler

The project includes a `main.go` file that serves as the entry point. I configured it to:

- Read a COOL source file (e.g., `myprogram.cl`).
- Process the file through lexing, parsing, semantic analysis, and code generation.
- Write the generated LLVM IR to `myprogram.ll`.

**Compilation Command:**

After generating `myprogram.ll`, I compile it into an executable using Clang:

```
clang -v myprogram.ll -o output -fuse-ld=lld -target x86_64-pc-windows-gnu
```

Some of the generated functions interoperate with C (for example, I/O functions), so the IR is designed for compatibility with the C runtime.

## How to Run

1. **Build the Compiler:**
   ```
   go build -o coolc main.go
   ```
2. **Compile a COOL Program:**
   ```
   ./coolc -i myprogram.cl -o myprogram.ll
   ```
   (Alternatively, I sometimes run `go run main.go` if using the hard-coded main.)
3. **Generate Executable:**
   ```
   clang -v myprogram.ll -o output -fuse-ld=lld -target x86_64-pc-windows-gnu
   ```
4. **Run the Executable:**
   ```
   ./output
   ```

## Final Notes

- **Semicolon Convention:**  
  Every expression in a block (except the last one) must end with a semicolon. The final expression is returned as the block’s value.

- **Error Handling:**  
  Semantic analysis detects cyclic inheritance and invalid inheritance (e.g., inheriting from Int, Bool, or String). Type errors are propagated, and a special "Error" type is used when needed.

- **Technical Precision:**  
  My code generation strategy involves careful handling of object layout, vtable generation, and method dispatch. I perform dynamic type checks and use bitcasts for boxing and unboxing values.

- **Potential Improvements:**  
  I plan to enhance runtime error reporting (for example, printing a runtime error message for division by zero), optimize the generated IR further, improve inlining and and eventually add LLVM code generation for arrays and imports.

