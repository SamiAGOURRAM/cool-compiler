# COOL Compiler

This project delivers a comprehensive implementation of a compiler for the COOL language (Classroom Object-Oriented Language), developed in Go using the [llir/llvm](https://github.com/llir/llvm) bindings to generate LLVM IR. The compiler transforms COOL source code into executable binaries via a multi-stage pipeline, handling complex object-oriented features including inheritance, dynamic dispatch, and runtime type checking.

## Compiler Architecture

The compiler follows a traditional multi-phase compilation pipeline with several sophisticated components:

### 1. Lexical Analysis & Parsing
The first phase constructs an Abstract Syntax Tree (AST) from COOL source code:

- **Custom Lexer**: Tokenizes the source file according to COOL's lexical specifications, handling string literals, numeric constants, identifiers, and operators.
- **Recursive Descent Parser**: Builds a structured AST from the token stream, capturing nested expressions, class definitions, and method declarations.
- **Syntactic Sugar Handling**: Processes syntactic variants such as direct assignments (`x <- expr`) versus declarations with initialization (`x : Type <- expr`).

### 2. Semantic Analysis
The second phase performs comprehensive static analysis to ensure type correctness:

- **Symbol Table Construction**: Builds a multi-level symbol environment that provides name resolution for:
  - Class-level scope (for attributes and methods)
  - Block-level scope (for local variables in expressions)
  - Proper handling of the implicit `self` reference

- **Inheritance Management**:
  - Constructs a complete class hierarchy graph with cycle detection
  - Validates inheritance constraints (e.g., prevents inheriting from `Int`, `Bool`, or `String`)
  - Implements method resolution order for proper method overriding
  - Calculates the cumulative attribute list for each class by traversing the inheritance chain

- **Type Checking System**:
  - Enforces COOL's static typing rules for expressions, assignments, and method calls
  - Validates conformance to declared types across all expressions
  - Handles the special `SELF_TYPE` construct for polymorphic return types

- **Error Recovery**:
  - Uses a error recovery mechanism to continue analysis after encountering errors
  - Reports detailed error messages with source location information
  - Substitutes error types when necessary to allow analysis to proceed

### 3. Code Generation
The third phase transforms the type-annotated AST into LLVM Intermediate Representation (IR):

- **LLVM Type Mapping**:
  - Maps COOL classes to LLVM struct types with a consistent layout pattern
  - Reserves field 0 in all objects for a virtual method table (vtable) pointer
  - Arranges object fields according to the inheritance hierarchy
  - Handles primitive types (`Int`, `Bool`, `String`) as boxed objects with special internal fields

- **Object Management**:
  - **Boxing/Unboxing**: Implements a systematic approach to convert between COOL's object model and LLVM's primitive types
  - **Memory Management**: Generates appropriate memory allocation calls for object creation
  - **Object Initialization**: Produces constructor functions that initialize vtable pointers and default attribute values

- **Method Dispatch Mechanisms**:
  - **Dynamic Dispatch**: Implements virtual method calls by:
    1. Extracting the vtable pointer from an object
    2. Computing the correct method index based on the class hierarchy
    3. Performing an indirect call through the vtable entry
  - **Static Dispatch**: Handles explicit type-directed method calls via direct function references

- **Control Flow Generation**:
  - **If-Expressions**: Creates branching control flow with phi nodes to merge results
  - **While-Loops**: Implements loop constructs with condition, body, and exit blocks
  - **Case Expressions**: Generates efficient type-based dispatch with runtime type checking
  - **Let Expressions**: Handles local variable scoping with appropriate lifetimes
  - **Block Expressions**: Ensures proper evaluation order and result propagation

- **Runtime Safety Features**:
  - **Division by Zero Detection**: Inserts runtime checks before division operations
  - **Array Bounds Checking**: Validates array indices before element access
  - **Runtime Errors**: Generates error handling code that reports meaningful messages


- **Binary Generation**: Compiles the optimized IR into an executable using Clang:
  ```
  clang -v myprogram.ll -o output -fuse-ld=lld -target x86_64-pc-windows-gnu
  ```

### Runtime System Support

#### Built-in Methods
The compiler provides implementations for essential built-in methods:

- **Object Class**:
  - `abort() : Object`: Terminates execution with an error message

- **IO Class**:
  - `out_string(x : String) : SELF_TYPE`: Displays a string to standard output
  - `out_int(x : Int) : SELF_TYPE`: Displays an integer to standard output

- **String Class**:
  - `length() : Int`: Calculates the string's character count
  - `concat(s : String) : String`: Combines two strings into a new string

### Array Support

The compiler provides support for arrays of any COOL type:

- **Array Declaration & Initialization**:
  - Syntax for declaring arrays of any class type
  - Support for array literals and dynamic allocation
  - Type checking to ensure array element compatibility

- **Memory Layout**:
  - Arrays use a consistent memory layout with:
    1. A vtable pointer for array operations
    2. An integer length field
    3. A pointer to the contiguous data storage

### Type Comparison Beyond Integers

The compiler implements comparison operations that work consistently across different data types:

- **Primitive Type Comparison**:
  - Standard numeric comparison for `Int` objects
  - Boolean equality for `Bool` objects
  - String comparison for `String` objects using lexicographic ordering

- **Object Comparison**:
  - Reference equality for object instances
  - Deep structural comparison when implemented by the class


## Usage Guide

To compile and run a COOL program:

1. Place your COOL source code in a file named `myprogram.cl` in the same directory as the compiler.

2. Run the compiler using Go:
   ```bash
   go run main.go
   ```

3. This will generate LLVM IR in a file named `myprogram.ll`.

4. Compile the generated LLVM IR into an executable using Clang:
   ```bash
   clang -v myprogram.ll -o program -fuse-ld=lld -target x86_64-pc-windows-gnu
   ```

5. Run your compiled program:
   ```bash
   ./program
   ```

The compiler automatically handles lexing, parsing, semantic analysis, and code generation. If there are any errors in your COOL program, they will be reported during compilation.
