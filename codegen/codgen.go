package codegen

import (
	"compilerProject/lexer"
	"compilerProject/parser/ast"
	"compilerProject/semant"
	"fmt"
	"sort"
	"strings"

	"github.com/llir/llvm/ir"
	"github.com/llir/llvm/ir/constant"
	"github.com/llir/llvm/ir/enum"
	"github.com/llir/llvm/ir/types"
	"github.com/llir/llvm/ir/value"
)

// CodegenContext now carries the LLVM module, a pointer to the current basic block for emitting instructions,
// a mapping for LLVM-level variables, the 'self' pointer, and a pointer to the semantic analyzer.
type CodegenContext struct {
	Module          *ir.Module
	CurrentBlock    *ir.Block
	LLVMSymbolTable map[string]value.Value // maps variable names to LLVM pointers
	Self            value.Value
	Semant          *semant.SemanticAnalyser
	//Mapping from COOL class names (e.g., "A", "Object", "Int", etc.) to LLVM types.
	LLVMClassTypes map[string]types.Type
	CurrentClass   string              // current class name
	Constructors   map[string]*ir.Func // New field: maps class names to their constructor functions
	MethodFuncs    map[string]*ir.Func // Map from method name to LLVM function
	ClassVTables   map[string][]methodEntry
	CurrentMethod  *ast.Method // Add this field

}


// NewCodegenContext constructs a new CodegenContext using the given semantic analyzer.
// It expects that the semant analyzer has already type-checked the AST and that a Main class
// with a main method exists.
func NewCodegenContext(semantAnalyzer *semant.SemanticAnalyser) *CodegenContext {
	module := ir.NewModule()
	ctx := &CodegenContext{
		Module:          module,
		LLVMSymbolTable: make(map[string]value.Value),
		Semant:          semantAnalyzer,
		Self:            nil,
		LLVMClassTypes:  make(map[string]types.Type),
		CurrentBlock:    nil,
		CurrentClass:    "",
		Constructors:    make(map[string]*ir.Func),
		MethodFuncs:     make(map[string]*ir.Func),
		ClassVTables:    make(map[string][]methodEntry),
	}

	// Build LLVM types for all COOL classes.
	// ctx.initializeBaseClassTypes()
    
    // Define Array class before building other types
    ctx.DefineArrayClass()
    
    // Now build LLVM types for all COOL classes
    ctx.BuildLLVMClassTypes()

    ctx.InstallBuiltinMethods()
    ctx.AddRuntimeFunctions()


	// Create the main entry function using the return type of Main.main.
	mainEntry, exists := semantAnalyzer.GlobalSymbolTable().ObjectEnv()["Main"]
	if !exists || mainEntry.Scope == nil {
		panic("Main class not found in global symbol table")
	}
	mainMethod, exists := mainEntry.Scope.Methods["main"]
	if !exists || mainMethod == nil || mainMethod.Signature == nil {
		panic("Main.main method not found")
	}
	coolRetType := mainMethod.Signature.Return.Value
	if coolRetType == "SELF_TYPE" {
		coolRetType = "Main"
	}
	retType := ctx.MapCoolTypeToLLVM(coolRetType)
	entryFn := module.NewFunc("main", retType)
	entryBlock := entryFn.NewBlock("entry")
	ctx.CurrentBlock = entryBlock
	return ctx
}

// GenExpr is our minimal expression generator handling [Int], [True], [False], [String],
// and variable references (including self).
func (ctx *CodegenContext) GenExpr(expr ast.Expression) value.Value {
	switch e := expr.(type) {
	case *ast.IntegerLiteral:
		return ctx.GenInt(e.Value)
	case *ast.BooleanLiteral:
		return ctx.GenBool(e.Value)
	case *ast.StringLiteral:
		return ctx.GenString(e.Value)
	case *ast.ObjectIdentifier:
		return ctx.GenVar(e)
	case *ast.InfixExpression:
		return ctx.GenInfixExpression(e)
	case *ast.UnaryExpression:
		return ctx.GenUnaryExpression(e)
	case *ast.DynamicDispatch:
		return ctx.GenDynamicDispatch(e)
	case *ast.StaticDispatch:
		return ctx.GenStaticDispatch(e)
	case *ast.LetExpression:
		return ctx.GenLetExpression(e)
	case *ast.NewExpression:
		return ctx.GenNewExpression(e)
	case *ast.Block:
		return ctx.GenBlockExpression(e)
	case *ast.IfExpression:
		return ctx.GenIfExpression(e)
	case *ast.CaseExpression:
		return ctx.GenCaseExpression(e)
	case *ast.WhileExpression:
		return ctx.GenWhileExpression(e)
	case *ast.IsVoidExpression:
		return ctx.GenIsVoidExpression(e)
	case *ast.AssignExpr:
		if _, ok := e.LeftExpr.(*ast.ArrayAccess); ok {
            return ctx.GenArrayAssignment(e)
        }
		return ctx.GenAssignment(e)
	case *ast.ArrayLiteral:
        return ctx.GenArrayLiteral(e)
        
    case *ast.ArrayAccess:
        return ctx.GenArrayAccess(e)

	// Additional cases (e.g., InfixExpression, Self) can be added here.
	default:
		panic(fmt.Sprintf("unsupported expression type: %T", expr))
	}
}

// GenVar generates code for variable lookup ([Var]).
// If the identifier is "self", it defers to GenSelf; otherwise, it loads the variable's value.
func (ctx *CodegenContext) GenVar(id *ast.ObjectIdentifier) value.Value {
	if id.Value == "self" {
		return ctx.GenSelf()
	}

	val, ok := ctx.LLVMSymbolTable[id.Value]
	if !ok {
		panic("undefined variable in gen var: " + id.Value)
	}

	// Check if this identifier is a parameter in the current method
	isParam := false
	if ctx.CurrentMethod != nil {
		for _, formal := range ctx.CurrentMethod.Formals {
			if formal.Name.Value == id.Value {
				isParam = true
				break
			}
		}
	}

	if isParam {
		// For parameters, they're already pointers to objects, return as is
		return val
	} else {
		// For attributes, they're pointers that need to be loaded
		ptrType, ok := val.Type().(*types.PointerType)
		if !ok {
			panic(fmt.Sprintf("expected pointer type for %s, got %T", id.Value, val.Type()))
		}
		return ctx.CurrentBlock.NewLoad(ptrType.ElemType, val)
	}
}

// GenSelf generates code for the 'self' expression ([Self]).
func (ctx *CodegenContext) GenSelf() value.Value {
	if ctx.Self == nil {
		panic("self is not defined in the current context")
	}
	return ctx.Self
}

// GenBool generates code for boolean literals ([True] and [False]).
func (ctx *CodegenContext) GenBool(val bool) value.Value {
	// Similar to GenInt but for Bool
	boolType := ctx.LLVMClassTypes["Bool"]
	objPtr := ctx.CurrentBlock.NewAlloca(boolType)

	ctor := ctx.Constructors["Bool"]
	ctx.CurrentBlock.NewCall(ctor, objPtr)

	valuePtr := ctx.CurrentBlock.NewGetElementPtr(
		boolType,
		objPtr,
		constant.NewInt(types.I32, 0),
		constant.NewInt(types.I32, 1),
	)
	ctx.CurrentBlock.NewStore(constant.NewBool(val), valuePtr)

	return objPtr
}

func (ctx *CodegenContext) GenInt(i int64) value.Value {
	// Get the LLVM type for Int.
	intType := ctx.LLVMClassTypes["Int"]

	// Compute the size of an Int object.
	sizeVal := getSizeOf(intType) // This returns a constant i32 representing the size

	// Look up (or declare) malloc.
	var mallocFn *ir.Func
	for _, f := range ctx.Module.Funcs {
		if f.Name() == "malloc" {
			mallocFn = f
			break
		}
	}
	if mallocFn == nil {
		mallocFn = ctx.Module.NewFunc("malloc", types.I8Ptr, ir.NewParam("size", types.I32))
	}

	// Allocate memory on the heap.
	rawPtr := ctx.CurrentBlock.NewCall(mallocFn, sizeVal)
	objPtr := ctx.CurrentBlock.NewBitCast(rawPtr, types.NewPointer(intType))

	// Call the Int constructor to set up the object (e.g. the vtable pointer).
	ctor := ctx.Constructors["Int"]
	if ctor == nil {
		panic("Int constructor not found")
	}
	ctx.CurrentBlock.NewCall(ctor, objPtr)

	// Get a pointer to the 'value' field (field index 1) of the Int object.
	valuePtr := ctx.CurrentBlock.NewGetElementPtr(
		intType,
		objPtr,
		constant.NewInt(types.I32, 0),
		constant.NewInt(types.I32, 1),
	)

	// Store the literal integer into the 'value' field.
	ctx.CurrentBlock.NewStore(constant.NewInt(types.I32, i), valuePtr)

	// Return the boxed integer (a pointer to the heap-allocated %Class.Int object).
	return objPtr
}

// BuildVTables builds and populates vtables for every class in the module.
func (ctx *CodegenContext) BuildVTables() {
	sa := ctx.Semant

	// Process classes in an order that ensures parents are processed before children
	processedClasses := make(map[string]bool)

	// Helper function to process a class and its parents recursively
	var processClass func(className string)
	processClass = func(className string) {
		// Skip if already processed
		if processedClasses[className] {
			return
		}

		// Get class info
		classEntry, exists := sa.GlobalSymbolTable().LookupObject(className)
		if !exists {
			panic(fmt.Sprintf("Class %s not found in global symbol table", className))
		}

		// Process parent class first if it exists
		if classEntry.Parent != "" && classEntry.Parent != className {
			processClass(classEntry.Parent)
		}

		// Build vtable for this class
		buildClassVTable(ctx, className)

		// Mark as processed
		processedClasses[className] = true
	}

	// Process all classes
	for className := range ctx.LLVMClassTypes {
		processClass(className)
	}
}

func buildClassVTable(ctx *CodegenContext, className string) {
	sa := ctx.Semant

	// Get class entry
	classEntry, exists := sa.GlobalSymbolTable().LookupObject(className)
	if !exists {
		panic(fmt.Sprintf("Class %s not found in global symbol table", className))
	}

	vtableName := fmt.Sprintf("vtable_%s", className)

	// Check if a global with this name already exists.
	var global *ir.Global
	for _, g := range ctx.Module.Globals {
		if g.Name() == vtableName {
			global = g
			break
		}
	}

	// Build complete vtable with inherited methods
	var vtableEntries []methodEntry

	// If we have a parent, start with the parent's vtable entries
	if classEntry.Parent != "" && classEntry.Parent != className {
		parentVtable := getVtableEntries(ctx, classEntry.Parent)
		vtableEntries = append(vtableEntries, parentVtable...)
	}

	// Get methods for this class
	var classMethodNames []string
	if classEntry.Scope != nil {
		for k := range classEntry.Scope.Methods {
			classMethodNames = append(classMethodNames, k)
		}
		sort.Strings(classMethodNames)
	}

	// Override parent methods or add new ones
	for _, methodName := range classMethodNames {
		// Check if this method overrides a parent method
		overrideIndex := -1
		for i, entry := range vtableEntries {
			if entry.name == methodName {
				overrideIndex = i
				break
			}
		}

		// Construct function name
		funcName := fmt.Sprintf("%s.%s", className, methodName)
		fn := findFunctionByName(ctx.Module, funcName)
		if fn == nil {
			panic(fmt.Sprintf("Function %s not found in module", funcName))
		}

		if overrideIndex >= 0 {
			// Override existing method
			vtableEntries[overrideIndex] = methodEntry{
				name:         methodName,
				functionName: funcName,
			}
		} else {
			// Add new method
			vtableEntries = append(vtableEntries, methodEntry{
				name:         methodName,
				functionName: funcName,
			})
		}
	}

	// If there are no methods, create an empty array
	if len(vtableEntries) == 0 {
		arrType := types.NewArray(0, types.I8Ptr)
		emptyArray := constant.NewArray(arrType) // Empty array, no elements

		if global == nil {
			global = ctx.Module.NewGlobalDef(vtableName, emptyArray)
			global.Immutable = true
		} else {
			global.Init = emptyArray
		}
		return
	}

	// Create LLVM array of function pointers
	arrType := types.NewArray(uint64(len(vtableEntries)), types.I8Ptr)
	entries := make([]constant.Constant, len(vtableEntries))

	for i, entry := range vtableEntries {
		// Get the function from the module again
		fn := findFunctionByName(ctx.Module, entry.functionName)
		if fn == nil {
			panic(fmt.Sprintf("Function %s not found in module", entry.functionName))
		}

		// Bitcast the function pointer to i8*
		entries[i] = constant.NewBitCast(fn, types.I8Ptr)
	}

	// Create a constant array initializer
	constArray := constant.NewArray(arrType, entries...)

	if global == nil {
		global = ctx.Module.NewGlobalDef(vtableName, constArray)
		global.Immutable = true
	} else {
		global.Init = constArray
	}

	// Store the vtable structure for later reference
	ctx.ClassVTables[className] = vtableEntries
}

// Helper struct to track method entries in vtables
type methodEntry struct {
	name         string
	functionName string // Store function name instead of the function value
}

// Get the complete vtable entries for a class
func getVtableEntries(ctx *CodegenContext, className string) []methodEntry {
	// If we've already computed this vtable, return it
	if entries, exists := ctx.ClassVTables[className]; exists {
		return entries
	}

	// Otherwise, build it now
	buildClassVTable(ctx, className)
	return ctx.ClassVTables[className]
}

func getVtableMethodNames(className string, sa *semant.SemanticAnalyser) []string {
	entry := sa.GlobalSymbolTable().ObjectEnv()[className].Scope.Methods
	if entry == nil {
		panic(fmt.Sprintf("Class %s not found in global symbol table", className))
	}
	// Assume that entry.Methods is a map[string]*ast.Method.
	// We iterate over the map keys to build the list of method names.
	methodNames := make([]string, 0, len(entry))
	for name := range entry {
		methodNames = append(methodNames, name)
	}
	// To have deterministic order (or to follow inheritance order in a real compiler),
	// sort the method names alphabetically here.
	sort.Strings(methodNames)
	return methodNames
}

// GenString generates code for string literals ([String]).
// It creates a global constant for the string and returns a pointer to it.
func (ctx *CodegenContext) GenString(s string) value.Value {
	// Get the LLVM type for String.
	strType := ctx.LLVMClassTypes["String"]

	// Compute the size of a String object.
	sizeVal := getSizeOf(strType) // Returns a constant i32 with the size.

	// Look up (or declare) malloc.
	var mallocFn *ir.Func
	for _, f := range ctx.Module.Funcs {
		if f.Name() == "malloc" {
			mallocFn = f
			break
		}
	}
	if mallocFn == nil {
		mallocFn = ctx.Module.NewFunc("malloc", types.I8Ptr, ir.NewParam("size", types.I32))
	}

	// Allocate memory on the heap.
	rawPtr := ctx.CurrentBlock.NewCall(mallocFn, sizeVal)
	objPtr := ctx.CurrentBlock.NewBitCast(rawPtr, types.NewPointer(strType))

	// Call the String constructor to set up the object (e.g. the vtable pointer).
	ctor := ctx.Constructors["String"]
	if ctor == nil {
		panic("String constructor not found")
	}
	ctx.CurrentBlock.NewCall(ctor, objPtr)

	// Get a pointer to the string data field (field index 1) of the String object.
	valuePtr := ctx.CurrentBlock.NewGetElementPtr(
		strType,
		objPtr,
		constant.NewInt(types.I32, 0),
		constant.NewInt(types.I32, 1),
	)

	// Create a global string constant for s.
	globalName := fmt.Sprintf(".str.%d", len(ctx.Module.Globals))
	globalStr := ctx.Module.NewGlobalDef(globalName, constant.NewCharArrayFromString(s))
	strVal := ctx.CurrentBlock.NewBitCast(globalStr, types.I8Ptr)

	// Store the string literal pointer into the data field.
	ctx.CurrentBlock.NewStore(strVal, valuePtr)

	// Return the boxed String (a pointer to the heap-allocated %Class.String object).
	return objPtr
}

func findFunctionByName(module *ir.Module, name string) *ir.Func {
	for _, f := range module.Funcs {
		if f.Name() == name {
			return f
		}
	}
	return nil
}
func (ctx *CodegenContext) RegisterArrayClass() {
    // Create Array class with necessary attributes
    arrayClass := &ast.Class{
        Token:    lexer.Token{Type: lexer.CLASS, Literal: "class"},
        Name:     &ast.TypeIdentifier{Value: "Array"},
        Parent:   &ast.TypeIdentifier{Value: "Object"},
        Features: []ast.Feature{},
    }

    // Add attributes for length and elements
    lengthAttr := &ast.Attribute{
        Name: &ast.ObjectIdentifier{Value: "length"},
        Type: &ast.TypeIdentifier{Value: "Int"},
        Init: nil,
    }
    elementsAttr := &ast.Attribute{
        Name: &ast.ObjectIdentifier{Value: "elements"},
        Type: &ast.TypeIdentifier{Value: "_ptr"}, // Use a special internal type for the elements pointer
        Init: nil,
    }
    
    // Add the attributes to the class
    arrayClass.Features = append(arrayClass.Features, lengthAttr, elementsAttr)

    // Add methods if needed (like get, set, length, etc.)
    // For now, we'll keep it minimal
    
    // Register the Array class with the semantic analyzer
    ctx.Semant.AddBaseClass(arrayClass, "null") // Default value is null
}

// GenProgram generates the LLVM IR for the entire COOL program.
func (ctx *CodegenContext) GenProgram(prog *ast.Program) {


	// 0b. Create BASE CLASS VTABLES first
	ctx.buildBaseVTables()

    // Register Array class with the semantic analyzer
    ctx.RegisterArrayClass()

	// 0c. Generate BASE CLASS CONSTRUCTORS
	baseClasses := []string{"Object", "Int", "Bool", "String", "IO", "Array"}
	for _, className := range baseClasses {
		if _, exists := ctx.Constructors[className]; !exists {
			dummyClass := &ast.Class{
				Name:     &ast.TypeIdentifier{Value: className},
				Features: []ast.Feature{},
			}
			ctor := ctx.GenConstructor(dummyClass)
			ctx.Constructors[className] = ctor
		}
	}

	// 1. First declare all method functions (but don't generate bodies yet)
	for _, class := range prog.Classes {
		for _, feature := range class.Features {
			if method, ok := feature.(*ast.Method); ok {
				ctx.DeclareMethod(class, method)
			}
		}
	}

	// 2. Now build the vtables
	ctx.BuildVTables()


	// 3. Generate method bodies now that vtables exist
	for _, class := range prog.Classes {
		for _, feature := range class.Features {
			if method, ok := feature.(*ast.Method); ok {
				ctx.GenMethodBody(class, method)
			}
		}
	}

	// 4. Generate and store constructors for each class.
	for _, class := range prog.Classes {
		// Only generate if not already created
		if _, exists := ctx.Constructors[class.Name.Value]; !exists {
			ctor := ctx.GenConstructor(class)
			ctx.Constructors[class.Name.Value] = ctor
		}
	}

	// 5. Generate the LLVM 'main' entry point.
	// Find the generated Main.main function.
	var mainMainFunc *ir.Func
	for _, f := range ctx.Module.Funcs {
		if f.Name() == "Main.main" {
			mainMainFunc = f
			break
		}
	}
	if mainMainFunc == nil {
		panic("Main.main function not found!")
	}

	// Allocate an instance of Main.
	mainInstance := ctx.CurrentBlock.NewAlloca(ctx.LLVMClassTypes["Main"])

	// Call the Main.init constructor.
	ctor := ctx.Constructors["Main"]
	ctx.CurrentBlock.NewCall(ctor, mainInstance)

	// Call Main.main and pass the instance of Main.
	call := ctx.CurrentBlock.NewCall(mainMainFunc, mainInstance)

	// Return the result of Main.main.
	ctx.CurrentBlock.NewRet(call)
}

func (ctx *CodegenContext) GenInfixExpression(expr *ast.InfixExpression) value.Value {
	leftBoxed := ctx.GenExpr(expr.Left)
	rightBoxed := ctx.GenExpr(expr.Right)

	switch expr.Operator {
	// Arithmetic operators: unbox, compute, and then box the result.
	case "+", "-", "*", "/":
		leftIntPtr := ctx.ensureIntPtr(leftBoxed)
		rightIntPtr := ctx.ensureIntPtr(rightBoxed)
		
		// Now unbox operands
		leftUnboxed := ctx.unboxInt(leftIntPtr)
		rightUnboxed := ctx.unboxInt(rightIntPtr)
		
		var result value.Value

		switch expr.Operator {
		case "+":
			result = ctx.CurrentBlock.NewAdd(leftUnboxed, rightUnboxed)
		case "-":
			result = ctx.CurrentBlock.NewSub(leftUnboxed, rightUnboxed)
		case "*":
			result = ctx.CurrentBlock.NewMul(leftUnboxed, rightUnboxed)
		case "/":
			// Check for division by zero
			zero := constant.NewInt(types.I32, 0)
			cmp := ctx.CurrentBlock.NewICmp(enum.IPredEQ, rightUnboxed, zero)
			fn := ctx.CurrentBlock.Parent
			okBlock := fn.NewBlock("div_ok")
			errorBlock := fn.NewBlock("div_error")
			ctx.CurrentBlock.NewCondBr(cmp, errorBlock, okBlock)

			// Error block: print error message and abort
			ctx.CurrentBlock = errorBlock

			// Create global string for div by zero error message if not exists
			var divZeroMsgGlobal *ir.Global
			for _, g := range ctx.Module.Globals {
				if g.Name() == "div_zero_msg" {
					divZeroMsgGlobal = g
					break
				}
			}
			if divZeroMsgGlobal == nil {
				divZeroMsg := constant.NewCharArrayFromString("ERROR: Division by zero\n")
				divZeroMsgGlobal = ctx.Module.NewGlobalDef("div_zero_msg", divZeroMsg)
			}

			// Find printf function
			var printfFunc *ir.Func
			for _, f := range ctx.Module.Funcs {
				if f.Name() == "printf" {
					printfFunc = f
					break
				}
			}

			// Print error message
			msgPtr := ctx.CurrentBlock.NewBitCast(divZeroMsgGlobal, types.I8Ptr)
			ctx.CurrentBlock.NewCall(printfFunc, msgPtr)

			// Call exit with code 1
			var exitFunc *ir.Func
			for _, f := range ctx.Module.Funcs {
				if f.Name() == "exit" {
					exitFunc = f
					break
				}
			}
			ctx.CurrentBlock.NewCall(exitFunc, constant.NewInt(types.I32, 1))
			ctx.CurrentBlock.NewUnreachable()

			// Ok block: perform division and continue
			ctx.CurrentBlock = okBlock
			result = ctx.CurrentBlock.NewSDiv(leftUnboxed, rightUnboxed)

		}
		// Box the result back into an Int object.
		return ctx.boxInt(result)

	// Relational operators (<, <=) produce booleans.
	case "<", "<=":
		leftUnboxed := ctx.unboxInt(leftBoxed)
		rightUnboxed := ctx.unboxInt(rightBoxed)
		var cmpRes value.Value
		if expr.Operator == "<" {
			cmpRes = ctx.CurrentBlock.NewICmp(enum.IPredSLT, leftUnboxed, rightUnboxed)
		} else {
			cmpRes = ctx.CurrentBlock.NewICmp(enum.IPredSLE, leftUnboxed, rightUnboxed)
		}
		return ctx.boxBool(cmpRes)

	case "=":
		// Check the types of the operands
		leftType := ctx.getTypeOfValue(leftBoxed)
		rightType := ctx.getTypeOfValue(rightBoxed)

		// If comparing strings
		if leftType == "String" && rightType == "String" {
			// Extract the char* pointers from String objects
			leftStrPtr := ctx.extractStringPtr(leftBoxed)
			rightStrPtr := ctx.extractStringPtr(rightBoxed)

			// Call strcmp from libc
			var strcmpFunc *ir.Func
			for _, f := range ctx.Module.Funcs {
				if f.Name() == "strcmp" {
					strcmpFunc = f
					break
				}
			}
			if strcmpFunc == nil {
				// Declare strcmp if not already declared
				strcmpFunc = ctx.Module.NewFunc("strcmp", types.I32,
					ir.NewParam("s1", types.I8Ptr),
					ir.NewParam("s2", types.I8Ptr))
			}

			// strcmp returns 0 if strings are equal
			cmpResult := ctx.CurrentBlock.NewCall(strcmpFunc, leftStrPtr, rightStrPtr)
			cmpIsZero := ctx.CurrentBlock.NewICmp(enum.IPredEQ, cmpResult, constant.NewInt(types.I32, 0))
			return ctx.boxBool(cmpIsZero)
		} else if leftType == "Int" && rightType == "Int" {
			leftUnboxed := ctx.unboxInt(leftBoxed)
			rightUnboxed := ctx.unboxInt(rightBoxed)
			cmpRes := ctx.CurrentBlock.NewICmp(enum.IPredEQ, leftUnboxed, rightUnboxed)
			return ctx.boxBool(cmpRes)
		} else if leftType == "Bool" && rightType == "Bool" {
			leftUnboxed := ctx.unboxBool(leftBoxed)
			rightUnboxed := ctx.unboxBool(rightBoxed)
			cmpRes := ctx.CurrentBlock.NewICmp(enum.IPredEQ, leftUnboxed, rightUnboxed)
			return ctx.boxBool(cmpRes)
		} else {
			// Just compare the pointers
			cmpRes := ctx.CurrentBlock.NewICmp(enum.IPredEQ, leftBoxed, rightBoxed)
			return ctx.boxBool(cmpRes)
		}

	// Logical operators: assume operands are Bool objects.
	case "&":
		leftBool := ctx.unboxBool(leftBoxed)
		rightBool := ctx.unboxBool(rightBoxed)
		andRes := ctx.CurrentBlock.NewAnd(leftBool, rightBool)
		return ctx.boxBool(andRes)
	case "|":
		leftBool := ctx.unboxBool(leftBoxed)
		rightBool := ctx.unboxBool(rightBoxed)
		orRes := ctx.CurrentBlock.NewOr(leftBool, rightBool)
		return ctx.boxBool(orRes)

	default:
		panic(fmt.Sprintf("unsupported infix operator: %s", expr.Operator))
	}
}

func (ctx *CodegenContext) ensureIntPtr(val value.Value) value.Value {
	// If the value is already a pointer to Int struct, return it as is
	if typ, ok := val.Type().(*types.PointerType); ok {
		if elementType := typ.ElemType; elementType == ctx.LLVMClassTypes["Int"] {
			return val
		}
	}
	
	// Otherwise, try to cast it to Int* if it's a generic pointer
	if typ, ok := val.Type().(*types.PointerType); ok {
		if typ.ElemType == types.I8 || typ.ElemType.Name() == "Object" {
			// Cast from i8* or Object* to Int*
			return ctx.CurrentBlock.NewBitCast(val, types.NewPointer(ctx.LLVMClassTypes["Int"]))
		}
	}
	
	// If we can't determine it's an Int, log a warning and return as is
	fmt.Printf("Warning: Could not ensure value is Int*: %v\n", val.Type())
	return val
}

func (ctx *CodegenContext) GenUnaryExpression(expr *ast.UnaryExpression) value.Value {
	operandBoxed := ctx.GenExpr(expr.Expr)
	switch expr.Operator {
	case "~":
		// Arithmetic negation:
		// Unbox the operand (assumed to be an Int) to get an i32.
		operandUnboxed := ctx.unboxInt(operandBoxed)
		// Compute 0 - operand.
		result := ctx.CurrentBlock.NewSub(constant.NewInt(types.I32, 0), operandUnboxed)
		// Box the result back into an Int object.
		return ctx.boxInt(result)
	case "not":
		// Logical NOT:
		// Unbox the operand (assumed to be a Bool) to get an i1.
		operandUnboxed := ctx.unboxBool(operandBoxed)
		// Compute NOT by XORing with 1.
		result := ctx.CurrentBlock.NewXor(operandUnboxed, constant.NewInt(types.I1, 1))
		// Box the result back into a Bool object.
		return ctx.boxBool(result)
	default:
		panic(fmt.Sprintf("unsupported unary operator: %s", expr.Operator))
	}
}

// BuildLLVMClassTypes builds an LLVM struct type for each COOL class based on the semantic analyzer's
// global symbol table and class hierarchy. Each struct's layout is:
//
//	[0] vtable pointer (i8*)
//	[1...] fields corresponding to the attributes (in inherited order)
func (ctx *CodegenContext) BuildLLVMClassTypes() {
	// First pass: Create an opaque LLVM struct type for every class.
	for className := range ctx.Semant.GlobalSymbolTable().ObjectEnv() {
		if className == "Array" {
			continue
		}

		structName := fmt.Sprintf("Class.%s", className)
		llvmStruct := types.NewStruct() // create an opaque struct type
		llvmStruct.SetName(structName)

		// Register the struct type with the module using NewTypeDef
		ctx.Module.NewTypeDef(structName, llvmStruct)

		ctx.LLVMClassTypes[className] = llvmStruct
	}

	// Second pass: Fill in the body (layout) for each struct.
	for className := range ctx.Semant.GlobalSymbolTable().ObjectEnv() {
		llvmType, ok := ctx.LLVMClassTypes[className]
		if !ok {
			fmt.Printf("WARNING: Class %s not found in LLVMClassTypes\n", className)
			continue
		}

		structType, ok := llvmType.(*types.StructType)
		if !ok {
			fmt.Printf("WARNING: Type for %s is not a struct type\n", className)
			continue
		}

		attrs := getAttributesForClass(ctx.Semant, className)
		fields := []types.Type{types.I8Ptr} // First field: vtable pointer

		for _, attr := range attrs {
			llvmAttrType := ctx.MapCoolTypeToLLVM(attr.Type.GetValue())
			fields = append(fields, llvmAttrType)
		}

		// Set the struct body and mark it as non-opaque
		structType.Fields = fields
		structType.Opaque = false

		if structType.Opaque {
			panic(fmt.Sprintf("Struct %s is still opaque after definition!", className))
		}

	}
}

// Base types are mapped directly; user-defined types are represented as pointers
// to their LLVM struct type.
func (ctx *CodegenContext) MapCoolTypeToLLVM(coolType string) types.Type {
	// Handle the special primitive types first
	if strings.HasPrefix(coolType, "Array[") && strings.HasSuffix(coolType, "]") {
        // It's an array type - we don't need to parse the element type for LLVM representation
        // since all arrays use the same Array class structure regardless of element type
        arrayStructType, ok := ctx.LLVMClassTypes["Array"]
        if !ok {
            panic("LLVM type for Array class not found")
        }
        return types.NewPointer(arrayStructType)
    }

	switch coolType {
	case "_i32":
		return types.I32
	case "_i1":
		return types.I1
	case "_str":
		return types.NewPointer(types.I8) // or however you represent strings
	case "_ptr":
        return types.I8Ptr // Generic pointer type
    
	}

	// Then handle the classes
	switch coolType {
	case "Int", "Bool", "String", "Object", "Array":
		// Base classes are boxed as pointers to their structs
		structType, ok := ctx.LLVMClassTypes[coolType]
		if !ok {
			panic(fmt.Sprintf("LLVM type for base class %s not found", coolType))
		}
		return types.NewPointer(structType)
	default:
		// User-defined classes are already pointers to structs
		structType, ok := ctx.LLVMClassTypes[coolType]
		if !ok {
			panic(fmt.Sprintf("Unknown COOL type: %s", coolType))
		}
		return types.NewPointer(structType)
	}
}

// getAttributesForClass returns an ordered list of attributes (as AttributeInfo) for the given class.
// It uses the semantic analyzer's global symbol table and class hierarchy to traverse from Object to the class.
func getAttributesForClass(sa *semant.SemanticAnalyser, className string) []*ast.Attribute {
	chain := getInheritanceChain(sa, className)
	var attributes []*ast.Attribute
	for _, clsName := range chain {
		entry, exists := sa.GlobalSymbolTable().ObjectEnv()[clsName]
		if !exists || entry.Class == nil {
			continue
		}
		// Iterate over features in source order.
		for _, feature := range entry.Class.Features {
			if attr, ok := feature.(*ast.Attribute); ok {
				if attr.Name.Value == "self" {
					continue
				}
				attributes = append(attributes, attr)
			}
		}
	}
	return attributes
}

// getInheritanceChain returns the inheritance chain for className as a slice of class names,
// starting with the root ("Object") and ending with className.
func getInheritanceChain(sa *semant.SemanticAnalyser, className string) []string {
	var chain []string
	current := className
	for {
		chain = append([]string{current}, chain...)
		parent, ok := sa.ClassHierarchy()[current]
		if !ok || parent == "" || current == "Object" {
			break
		}
		current = parent
	}
	if len(chain) == 0 || chain[0] != "Object" {
		chain = append([]string{"Object"}, chain...)
	}
	return chain
}

func (ctx *CodegenContext) GenDynamicDispatch(expr *ast.DynamicDispatch) value.Value {
	// 1. Evaluate the receiver expression.
	receiver := ctx.GenExpr(expr.Receiver)

	// 2. Determine the static type of the receiver.
	var receiverStaticType string
	if id, ok := expr.Receiver.(*ast.ObjectIdentifier); ok && id.Value == "self" {
		// When the receiver is self, use the current class stored in the context.
		receiverStaticType = ctx.CurrentClass
	} else {
		// Retrieve the current scope using the current class.
		classEntry, exists := ctx.Semant.GlobalSymbolTable().LookupObject(ctx.CurrentClass)
		if !exists || classEntry.Scope == nil {
			panic(fmt.Sprintf("No symbol table for current class %s", ctx.CurrentClass))
		}
		receiverStaticType = getStaticTypeName(expr.Receiver, ctx.Semant, classEntry.Scope)
	}

	// 3. Compute the method index in the vtable for this class.
	methodIndex := getMethodIndex(ctx, receiverStaticType, expr.Method.Value, ctx.Semant)

	// 4. Get the vtable pointer from the receiver.
	// Get actual struct type from pointer type
	ptrType, ok := receiver.Type().(*types.PointerType)
	if !ok {
		panic(fmt.Sprintf("Receiver is not a pointer type: %v", receiver.Type()))
	}

	structType, ok := ptrType.ElemType.(*types.StructType)
	if !ok {
		panic(fmt.Sprintf("Receiver does not point to struct: %v", ptrType.ElemType))
	}

	// Access vtable pointer (first field)
	vtablePtrPtr := ctx.CurrentBlock.NewGetElementPtr(
		structType,
		receiver,
		constant.NewInt(types.I32, 0), // struct pointer
		constant.NewInt(types.I32, 0), // vtable field index
	)
	// Load the raw vtable pointer (i8*).
	vtableRaw := ctx.CurrentBlock.NewLoad(types.I8Ptr, vtablePtrPtr)

	// 5. Cast the vtable pointer to a pointer to i8* (an array of function pointers).
	vtablePtr := ctx.CurrentBlock.NewBitCast(vtableRaw, types.NewPointer(types.I8Ptr))
	// Get the method pointer from the vtable using GEP.
	methodEntryPtr := ctx.CurrentBlock.NewGetElementPtr(
		types.I8Ptr, // element type is i8*
		vtablePtr,
		constant.NewInt(types.I32, int64(methodIndex)),
	)
	// 6. Load the raw method pointer.
	methodRaw := ctx.CurrentBlock.NewLoad(types.I8Ptr, methodEntryPtr)

	// 7. Cast it to the proper function pointer type.
	fnType := getFunctionTypeFromMethod(expr.Method, receiverStaticType, ctx.Semant, ctx)
	targetFnPtrType := types.NewPointer(fnType)
	targetFn := ctx.CurrentBlock.NewBitCast(methodRaw, targetFnPtrType)

	// 8. Evaluate the argument expressions.
	var argValues []value.Value
	for _, arg := range expr.Arguments {
		argValues = append(argValues, ctx.GenExpr(arg))
	}
	// Prepend the receiver as the first argument.
	callArgs := append([]value.Value{receiver}, argValues...)

	// 9. Perform the indirect function call.
	return ctx.CurrentBlock.NewCall(targetFn, callArgs...)
}

func getStaticTypeName(receiver ast.Expression, sa *semant.SemanticAnalyser, currentScope *semant.SymbolTable) string {
	return sa.GetExpressionType(receiver, currentScope)
}

// getMethodIndex returns the index of methodName in the vtable for the class given by className.
// It looks up the method in the symbol table (and recurses up the inheritance chain if necessary).
func getMethodIndex(ctx *CodegenContext, className string, methodName string, sa *semant.SemanticAnalyser) int {

	// Get the vtable entries for this class
	vtable := getVtableEntries(ctx, className)

	// Find the method in the vtable
	for i, entry := range vtable {
		if entry.name == methodName {
			return i
		}
	}

	panic(fmt.Sprintf("Method %s not found in class %s vtable", methodName, className))
}

// getFunctionTypeFromMethod returns an LLVM function type for a COOL method.
// It uses the context's MapCoolTypeToLLVM function to convert COOL type names to LLVM types.
// For SELF_TYPE, we substitute the current class.
func getFunctionTypeFromMethod(methodIdent *ast.ObjectIdentifier, receiverStaticType string, sa *semant.SemanticAnalyser, ctx *CodegenContext) types.Type {
	// Lookup the method entry in the semantic analyzer using the receiver's type.
	methodEntry, exists := sa.GlobalSymbolTable().LookupMethod(receiverStaticType, methodIdent.Value)
	if !exists || methodEntry.Signature == nil {
		panic(fmt.Sprintf("method %s not found in class %s", methodIdent.Value, receiverStaticType))
	}
	methodSig := methodEntry.Signature

	// Determine the return type: if declared as SELF_TYPE, substitute with receiver's type.
	var retType types.Type
	if methodSig.Return.Value == "SELF_TYPE" {
		retType = ctx.MapCoolTypeToLLVM(receiverStaticType)
	} else {
		retType = ctx.MapCoolTypeToLLVM(methodSig.Return.Value)
	}

	// The first parameter is always 'self' of the receiver's type.
	paramTypes := []types.Type{ctx.MapCoolTypeToLLVM(receiverStaticType)}
	// Add formal parameter types.
	for _, formal := range methodSig.Formals {
		paramTypes = append(paramTypes, ctx.MapCoolTypeToLLVM(formal.Type.Value))
	}
	// Return the LLVM function type.
	return types.NewFunc(retType, paramTypes...)
}

func (ctx *CodegenContext) GenStaticDispatch(expr *ast.StaticDispatch) value.Value {
	// 1. Evaluate the receiver expression.
	receiver := ctx.GenExpr(expr.Receiver)

	// 2. Get the explicit static type from the dispatch node.
	//    (expr.Type is a *ast.TypeIdentifier; we use its Value field.)
	staticType := expr.Type.Value

	// 3. Map the COOL type to its LLVM type.
	targetType := ctx.MapCoolTypeToLLVM(staticType)

	// 4. Cast the receiver to the explicitly specified static type.
	//    This ensures that the vtable we use is that for the static type.
	castedReceiver := ctx.CurrentBlock.NewBitCast(receiver, targetType)

	// 5. Use the explicit static type when computing the method index.
	receiverStaticType := staticType
	methodIndex := getMethodIndex(ctx, receiverStaticType, expr.Method.Value, ctx.Semant)

	// 6. Extract the vtable pointer from the casted receiver.
	//    Since castedReceiver is a pointer, we first get its pointed-to (struct) type.
	ptrType, ok := castedReceiver.Type().(*types.PointerType)
	if !ok {
		panic("static dispatch: castedReceiver is not a pointer type")
	}
	vtablePtrPtr := ctx.CurrentBlock.NewGetElementPtr(
		ptrType.ElemType, // use the pointed-to (struct) type
		castedReceiver,
		constant.NewInt(types.I32, 0),
		constant.NewInt(types.I32, 0),
	)
	// 7. Load the raw vtable pointer (expected to be of type i8*).
	vtableRaw := ctx.CurrentBlock.NewLoad(types.I8Ptr, vtablePtrPtr)
	// 8. Cast the vtable pointer to a pointer-to-i8*.
	vtablePtr := ctx.CurrentBlock.NewBitCast(vtableRaw, types.NewPointer(types.I8Ptr))
	// 9. Use GEP on the vtable to get the pointer to the method entry.
	methodEntryPtr := ctx.CurrentBlock.NewGetElementPtr(
		types.I8Ptr, // element type is i8*
		vtablePtr,
		constant.NewInt(types.I32, int64(methodIndex)),
	)
	// 10. Load the raw method pointer (of type i8*).
	methodRaw := ctx.CurrentBlock.NewLoad(types.I8Ptr, methodEntryPtr)

	// 11. Look up the method signature from the symbol table and build its LLVM function type.
	//     Here, getFunctionTypeFromMethod uses receiverStaticType.
	fnType := getFunctionTypeFromMethod(expr.Method, receiverStaticType, ctx.Semant, ctx)
	targetFnPtrType := types.NewPointer(fnType)
	// 12. Bitcast the raw method pointer to the proper function pointer type.
	targetFn := ctx.CurrentBlock.NewBitCast(methodRaw, targetFnPtrType)

	// 13. Evaluate the argument expressions.
	var argValues []value.Value
	for _, arg := range expr.Arguments {
		argValues = append(argValues, ctx.GenExpr(arg))
	}
	// The call argument list starts with the casted receiver.
	callArgs := append([]value.Value{castedReceiver}, argValues...)

	// 14. Perform the indirect function call.
	return ctx.CurrentBlock.NewCall(targetFn, callArgs...)
}

func (ctx *CodegenContext) GenLetExpression(expr *ast.LetExpression) value.Value {
	// Save any existing bindings that might be overridden.
	saved := make(map[string]value.Value)

	// Process each binding in the order declared.
	for _, binding := range expr.Bindings {
		name := binding.Name.Value
		// Save the previous binding (if any)
		if old, exists := ctx.LLVMSymbolTable[name]; exists {
			saved[name] = old
		}
		// Map the COOL declared type to an LLVM type.
		llvmType := ctx.MapCoolTypeToLLVM(binding.Type.GetValue())
		// Allocate space for the variable (in the current block).
		ptr := ctx.CurrentBlock.NewAlloca(llvmType)

		var initVal value.Value
		if binding.Init != nil {
			// Evaluate the initialization expression.
			initVal = ctx.GenExpr(binding.Init)
		} else {
			// No initialization: use default values and box them.
			switch binding.Type.GetValue() {
			case "Int":
				initVal = ctx.boxInt(constant.NewInt(types.I32, 0))
			case "Bool":
				initVal = ctx.boxBool(constant.NewInt(types.I1, 0))
			case "String":
				initVal = ctx.GenString("")
			default:
				// For user-defined types and others, default is void (null pointer).
				ptrType, ok := llvmType.(*types.PointerType)
				if !ok {
					panic("default initialization: expected pointer type")
				}
				initVal = constant.NewNull(ptrType)
			}
		}

		// Store the initial value into the allocated memory.
		ctx.CurrentBlock.NewStore(initVal, ptr)
		// Update the LLVM symbol table with this new binding.
		ctx.LLVMSymbolTable[name] = ptr
	}

	// Evaluate the body of the let expression in the extended environment.
	result := ctx.GenExpr(expr.In)

	// Restore any overwritten entries.
	for name, oldVal := range saved {
		ctx.LLVMSymbolTable[name] = oldVal
	}
	// Remove the newly added bindings.
	for _, binding := range expr.Bindings {
		delete(ctx.LLVMSymbolTable, binding.Name.Value)
	}

	return result
}

// getSizeOf returns a constant i32 representing the size (in bytes) of the given LLVM type.
// In a full implementation you would compute this using the module's DataLayout.
// Here we use a stub that returns a fixed value (for example, 64 bytes).
func getSizeOf(t types.Type) constant.Constant {
	switch ty := t.(type) {
	case *types.IntType:
		// Compute size in bytes = (bitWidth + 7) / 8.
		bytes := (ty.BitSize + 7) / 8
		return constant.NewInt(types.I32, int64(bytes))
	case *types.PointerType:
		// Assume a 64-bit target: pointer size is 8 bytes.
		return constant.NewInt(types.I32, 8)
	case *types.ArrayType:
		// Compute size as: number of elements * size of element type.
		elemSizeConst := getSizeOf(ty.ElemType)
		intConst, ok := elemSizeConst.(*constant.Int)
		if !ok {
			panic("expected element size constant to be an integer")
		}
		elemSize := intConst.X.Int64()
		return constant.NewInt(types.I32, int64(ty.Len)*elemSize)
	case *types.StructType:
		if ty.Opaque {
			panic("getSizeOf: cannot compute size of opaque struct type")
		}
		total := int64(0)
		// Sum sizes of fields (ignoring alignment/padding).
		for _, field := range ty.Fields {
			fieldSizeConst := getSizeOf(field)
			intConst, ok := fieldSizeConst.(*constant.Int)
			if !ok {
				panic("expected field size constant to be an integer")
			}
			total += intConst.X.Int64()
		}
		return constant.NewInt(types.I32, total)
	default:
		panic(fmt.Sprintf("getSizeOf: unsupported type %T", t))
	}
}

func (ctx *CodegenContext) GenBlockExpression(block *ast.Block) value.Value {
	var result value.Value

	// Evaluate each expression in order
	for _, expr := range block.Expressions {
		result = ctx.GenExpr(expr)

		// If the current block is terminated (e.g., by a branch instruction)
		// and there are more expressions to process, we need to create a new block
		if blockIsTerminated(ctx.CurrentBlock) {
			// No need to add another terminator - just return the result
			return result
		}
	}

	// No automatic returns here! Let the caller decide if a return is needed
	return result
}

func (ctx *CodegenContext) GenIfExpression(ifExpr *ast.IfExpression) value.Value {
	// 1. Evaluate the condition (which returns a boxed Bool)
	condBoxed := ctx.GenExpr(ifExpr.Condition)
	condVal := ctx.unboxBool(condBoxed) // Unbox to get an i1

	// 2. Retrieve the current function from the current block.
	fn := ctx.CurrentBlock.Parent

	// 3. Create basic blocks for the then, else, and merge.
	thenBlock := fn.NewBlock("if_then")
	elseBlock := fn.NewBlock("if_else")
	mergeBlock := fn.NewBlock("if_merge")

	// 4. Emit a conditional branch using the unboxed condition.
	ctx.CurrentBlock.NewCondBr(condVal, thenBlock, elseBlock)

	// 5. Then branch.
	ctx.CurrentBlock = thenBlock
	thenVal := ctx.GenExpr(ifExpr.Consequence)
	thenBlockFinal := ctx.CurrentBlock
	thenBlockFinal.NewBr(mergeBlock)

	// 6. Else branch.
	ctx.CurrentBlock = elseBlock
	elseVal := ctx.GenExpr(ifExpr.Alternative)
	elseBlockFinal := ctx.CurrentBlock
	elseBlockFinal.NewBr(mergeBlock)

	// 7. Merge block.
	ctx.CurrentBlock = mergeBlock
	phi := mergeBlock.NewPhi(
		&ir.Incoming{X: thenVal, Pred: thenBlockFinal},
		&ir.Incoming{X: elseVal, Pred: elseBlockFinal},
	)

	// Stay in the merge block.
	ctx.CurrentBlock = mergeBlock
	return phi
}

// InstanceOfFunc returns the LLVM function for instance_of, declaring it if necessary.
// The signature is assumed to be: i1 (i8*, i8*)
func (ctx *CodegenContext) InstanceOfFunc() *ir.Func {
	var instOf *ir.Func
	for _, f := range ctx.Module.Funcs {
		if f.Name() == "instance_of" {
			instOf = f
			break
		}
	}
	if instOf == nil {
		instOf = ctx.Module.NewFunc("instance_of", types.I1,
			ir.NewParam("obj", types.I8Ptr),
			ir.NewParam("vtable", types.I8Ptr))
	}
	return instOf
}

// AbortCaseFunc returns a function that aborts a case expression.
// Its signature is void(), and it should never return.
func (ctx *CodegenContext) AbortCaseFunc() *ir.Func {
	var abortFn *ir.Func
	for _, f := range ctx.Module.Funcs {
		if f.Name() == "abort_case" {
			abortFn = f
			break
		}
	}
	if abortFn == nil {
		abortFn = ctx.Module.NewFunc("abort_case", types.Void)
	}
	return abortFn
}

func (ctx *CodegenContext) GenCaseExpression(caseExpr *ast.CaseExpression) value.Value {
	// Evaluate the scrutinee.
	scrutinee := ctx.GenExpr(caseExpr.Expr)
	fn := ctx.CurrentBlock.Parent
	numBranches := len(caseExpr.Cases)
	if numBranches == 0 {
		panic("case expression with no branches")
	}

	// Create slices to hold test and value blocks and branch results.
	branchTestBlocks := make([]*ir.Block, numBranches)
	branchValueBlocks := make([]*ir.Block, numBranches)
	branchResults := make([]value.Value, numBranches)

	for i := 0; i < numBranches; i++ {
		branchTestBlocks[i] = fn.NewBlock(fmt.Sprintf("case_test_%d", i))
		branchValueBlocks[i] = fn.NewBlock(fmt.Sprintf("case_value_%d", i))
	}

	// Create a fail block (if no branch matches) and a merge block.
	failBlock := fn.NewBlock("case_fail")
	mergeBlock := fn.NewBlock("case_merge")

	// From the current block, unconditionally branch to the first branch test block.
	ctx.CurrentBlock.NewBr(branchTestBlocks[0])

	// For each branch, generate code.
	for i, branch := range caseExpr.Cases {
		// Set insertion point to the test block.
		ctx.CurrentBlock = branchTestBlocks[i]
		branchType := branch.Type.Value

		// Assume a global vtable constant exists named "vtable_<branchType>".
		vtableGlobalName := fmt.Sprintf("vtable_%s", branchType)
		var vtableGlobal value.Value
		for _, g := range ctx.Module.Globals {
			if g.Name() == vtableGlobalName {
				vtableGlobal = g
				break
			}
		}
		if vtableGlobal == nil {
			panic(fmt.Sprintf("vtable for type %s not found", branchType))
		}

		// Upcast scrutinee to i8*.
		scrutineeObj := ctx.CurrentBlock.NewBitCast(scrutinee, types.I8Ptr)

		// FIXED: Convert the vtable to i8* as expected by instance_of
		vtableBitCast := ctx.CurrentBlock.NewBitCast(vtableGlobal, types.I8Ptr)

		// Call instance_of to test if scrutinee is an instance of branchType.
		condTest := ctx.CurrentBlock.NewCall(ctx.InstanceOfFunc(), scrutineeObj, vtableBitCast)

		// Determine next test block: if this is not the last branch, then branchTestBlocks[i+1], else failBlock.
		var nextTest *ir.Block
		if i+1 < numBranches {
			nextTest = branchTestBlocks[i+1]
		} else {
			nextTest = failBlock
		}
		// If the type test succeeds, jump to branch's value block; otherwise, to next test.
		ctx.CurrentBlock.NewCondBr(condTest, branchValueBlocks[i], nextTest)

		// In the branch value block, generate code.
		ctx.CurrentBlock = branchValueBlocks[i]
		// Downcast scrutinee to branch's LLVM type.
		branchLLVMType := ctx.MapCoolTypeToLLVM(branchType)
		downcasted := ctx.CurrentBlock.NewBitCast(scrutinee, branchLLVMType)

		// Add the branch identifier to the symbol table if specified
		if branch.Name.Value != "_" {
			ctx.LLVMSymbolTable[branch.Name.Value] = downcasted
		}

		// Evaluate the branch body
		branchResults[i] = ctx.GenExpr(branch.Expr)

		// Only add a branch if the block isn't already terminated
		if !blockIsTerminated(ctx.CurrentBlock) {
			ctx.CurrentBlock.NewBr(mergeBlock)
		}
	}

	// Fail block: if no branch matches (calls abort_case and finishes the case body).
	ctx.CurrentBlock = failBlock
	ctx.CurrentBlock.NewCall(ctx.AbortCaseFunc(), nil...)
	ctx.CurrentBlock.NewUnreachable() // ensuring the fail block ends.

	// Merge block: create a phi node merging all branch results.
	ctx.CurrentBlock = mergeBlock
	incomings := make([]*ir.Incoming, numBranches)
	for i := 0; i < numBranches; i++ {
		incomings[i] = &ir.Incoming{
			X:    branchResults[i],
			Pred: branchValueBlocks[i],
		}
	}
	phi := mergeBlock.NewPhi(incomings...)

	// Update current block to be the merge block
	ctx.CurrentBlock = mergeBlock

	return phi
}
func (ctx *CodegenContext) GenAssignment(assign *ast.AssignExpr) value.Value {
	// Check that we're not trying to assign to "self".
	if assign.Name.Value == "self" {
		panic("cannot assign to self")
	}

	// Generate the code for the right-hand side expression.
	rhsVal := ctx.GenExpr(assign.Value)

	// If the right-hand side is an array access, ensure it's properly cast to Int*
	// since we only support Array[Int] for now
	if _, ok := assign.Value.(*ast.ArrayAccess); ok {
		intType := ctx.LLVMClassTypes["Int"]
		rhsVal = ctx.CurrentBlock.NewBitCast(rhsVal, types.NewPointer(intType))
	}

	// Look up the pointer for the variable in the LLVM symbol table.
	ptr, ok := ctx.LLVMSymbolTable[assign.Name.Value]
	if !ok {
		panic("undefined variable in assignment: " + assign.Name.Value)
	}

	// Generate a store instruction to store rhsVal into ptr.
	ctx.CurrentBlock.NewStore(rhsVal, ptr)

	// In COOL, the value of an assignment expression is the value assigned.
	return rhsVal
}

func (ctx *CodegenContext) GenConstructor(class *ast.Class) *ir.Func {
	// Construct the constructor function name, e.g. "B.init"
	fnName := fmt.Sprintf("%s.init", class.Name.Value)
	// Get the LLVM type for this class (should be a pointer type).
	selfType := ctx.MapCoolTypeToLLVM(class.Name.Value)
	selfParam := ir.NewParam("self", selfType)
	// Create the constructor function; it returns self.
	fn := ctx.Module.NewFunc(fnName, selfType, selfParam)
	entry := fn.NewBlock("entry")

	// Save previous context.
	oldBlock := ctx.CurrentBlock
	ctx.CurrentBlock = entry
	ctx.Self = selfParam
	ctx.CurrentClass = class.Name.Value

	// Initialize vtable pointer
	vtablePtrPtr := ctx.CurrentBlock.NewGetElementPtr(
		ctx.Self.Type().(*types.PointerType).ElemType, // underlying struct type
		ctx.Self,
		constant.NewInt(types.I32, 0), // first index (the object itself)
		constant.NewInt(types.I32, 0), // field index 0: vtable pointer
	)

	vtableGlobalName := fmt.Sprintf("vtable_%s", class.Name.Value)
	var vtableGlobal value.Value
	for _, g := range ctx.Module.Globals {
		if g.Name() == vtableGlobalName {
			vtableGlobal = g
			break
		}
	}
	if vtableGlobal == nil {
		panic(fmt.Sprintf("vtable global %s not found", vtableGlobalName))
	}

	vtablePtr := ctx.CurrentBlock.NewBitCast(vtableGlobal, types.I8Ptr)
	ctx.CurrentBlock.NewStore(vtablePtr, vtablePtrPtr)

	// Retrieve attribute list (attributes start at index 1).
	attrs := getAttributesForClass(ctx.Semant, class.Name.Value)

	// FIRST PASS: Register all attributes in the symbol table
	for i, attr := range attrs {
		// Compute pointer to attribute field: index = i + 1
		attrIndex := int64(i + 1)
		attrPtr := ctx.CurrentBlock.NewGetElementPtr(
			ctx.Self.Type().(*types.PointerType).ElemType,
			ctx.Self,
			constant.NewInt(types.I32, 0),
			constant.NewInt(types.I32, attrIndex),
		)

		// Store the pointer in the symbol table.
		ctx.LLVMSymbolTable[attr.Name.Value] = attrPtr
	}

	// SECOND PASS: Initialize all attributes
for _, attr := range attrs {
    // Get the pointer from the symbol table
    attrPtr := ctx.LLVMSymbolTable[attr.Name.Value]

    // Generate the initialization value
    var initVal value.Value
    if attr.Init != nil {
        // Generate the initialization expression
        initVal = ctx.GenExpr(attr.Init)
    } else {
        // Create a default value based on the type
        coolType := attr.Type.GetValue()
        
        if coolType == "_i32" || coolType == "_i1" || coolType == "_str" || coolType == "_ptr" {
            // Handle primitive attribute types (internal to Array/Int/Bool/String implementations)
            if coolType == "_i32" {
                initVal = constant.NewInt(types.I32, 0)
            } else if coolType == "_i1" {
                initVal = constant.NewInt(types.I1, 0)
            } else if coolType == "_str" || coolType == "_ptr" {
                initVal = constant.NewNull(types.NewPointer(types.I8))
            }
        } else {
            // Handle proper COOL types that need boxed objects
            switch coolType {
            case "Int":
                initVal = ctx.GenInt(0)
            case "Bool":
                initVal = ctx.GenBool(false)
            case "String":
                initVal = ctx.GenString("")
            default:
                // For class types, create a new instance
                if constructor, ok := ctx.Constructors[coolType]; ok {
                    // Allocate memory for the object
                    classType := ctx.LLVMClassTypes[coolType]
                    sizeVal := getSizeOf(classType)
                    rawPtr := ctx.CurrentBlock.NewCall(ctx.getMallocFn(), sizeVal)
                    objPtr := ctx.CurrentBlock.NewBitCast(rawPtr, types.NewPointer(classType))
                    
                    // Call the constructor
                    ctx.CurrentBlock.NewCall(constructor, objPtr)
                    initVal = objPtr
                } else {
                    // Fallback to null for unknown types
                    llvmType := ctx.MapCoolTypeToLLVM(coolType)
                    ptrType, ok := llvmType.(*types.PointerType)
                    if !ok {
                        panic(fmt.Sprintf("expected pointer type for type %s", coolType))
                    }
                    initVal = constant.NewNull(ptrType)
                }
            }
        }
    }

		// Store the value to the attribute field
		ctx.CurrentBlock.NewStore(initVal, attrPtr)
	}

	ctx.CurrentBlock.NewRet(ctx.Self)
	ctx.CurrentBlock = oldBlock
	ctx.Self = nil
	ctx.CurrentClass = ""
	return fn
}

func (ctx *CodegenContext) GenNewExpression(expr *ast.NewExpression) value.Value {

	var className string
	if expr.Type.Value == "SELF_TYPE" {
		className = ctx.CurrentClass
	} else {
		className = expr.Type.Value
	}

	// Retrieve the LLVM type for the class.
	classLLVMType, exists := ctx.LLVMClassTypes[className]
	if !exists {
		panic(fmt.Sprintf("Type %s not found in LLVMClassTypes", className))
	}

	// Compute the size of the object.
	sizeVal := getSizeOf(classLLVMType)

	// Look up (or declare) malloc.
	var mallocFn *ir.Func
	for _, f := range ctx.Module.Funcs {
		if f.Name() == "malloc" {
			mallocFn = f
			break
		}
	}
	if mallocFn == nil {
		mallocFn = ctx.Module.NewFunc("malloc", types.I8Ptr, ir.NewParam("size", types.I32))
	}

	// Allocate memory on the heap.
	rawPtr := ctx.CurrentBlock.NewCall(mallocFn, sizeVal)
	targetPtrType := types.NewPointer(classLLVMType)
	objPtr := ctx.CurrentBlock.NewBitCast(rawPtr, targetPtrType)

	// Look up the constructor.
	ctor, exists := ctx.Constructors[className]
	if !exists || ctor == nil {
		panic(fmt.Sprintf("Constructor for class %s not found", className))
	}

	// Call the constructor to initialize the object.
	initializedObj := ctx.CurrentBlock.NewCall(ctor, objPtr)
	return initializedObj
}

func (ctx *CodegenContext) GenIsVoidExpression(expr *ast.IsVoidExpression) value.Value {
	// Evaluate the inner expression.
	v := ctx.GenExpr(expr.Expr)

	// Check if v is a pointer. If not, assume it's never void.
	ptrType, ok := v.Type().(*types.PointerType)
	var cmp value.Value
	if !ok {
		cmp = constant.NewInt(types.I1, 0)
	} else {
		// Create a null constant for the pointer type.
		nullVal := constant.NewNull(ptrType)
		// Compare v to null.
		cmp = ctx.CurrentBlock.NewICmp(enum.IPredEQ, v, nullVal)
	}
	// Box the raw i1 into a Bool object.
	return ctx.boxBool(cmp)
}

func (ctx *CodegenContext) GenWhileExpression(whileExpr *ast.WhileExpression) value.Value {
	// Retrieve the current function from the current block.
	fn := ctx.CurrentBlock.Parent

	// Create three basic blocks: one for the loop condition, one for the loop body, and one for exit.
	condBlock := fn.NewBlock("while_cond")
	bodyBlock := fn.NewBlock("while_body")
	exitBlock := fn.NewBlock("while_exit")

	// Branch from the current block to the condition block.
	ctx.CurrentBlock.NewBr(condBlock)

	// Condition block:
	ctx.CurrentBlock = condBlock
	condBoxed := ctx.GenExpr(whileExpr.Condition)
	// Unbox the Bool to get an i1 value.
	condVal := ctx.unboxBool(condBoxed)
	// Branch: if condition true, go to body; if false, go to exit.
	ctx.CurrentBlock.NewCondBr(condVal, bodyBlock, exitBlock)

	// Body block:
	ctx.CurrentBlock = bodyBlock
	_ = ctx.GenExpr(whileExpr.Body) // Evaluate body; result is discarded.
	if !blockIsTerminated(ctx.CurrentBlock) {
		ctx.CurrentBlock.NewBr(condBlock)
	}

	// Exit block:
	ctx.CurrentBlock = exitBlock
	// In COOL a while loop yields void. Represent void as a null pointer of type Object.
	objLLVMType := ctx.MapCoolTypeToLLVM("Object")
	ptrType, ok := objLLVMType.(*types.PointerType)
	if !ok {
		panic("Object type is not a pointer type")
	}
	voidVal := constant.NewNull(ptrType)

	// Set current block to exit.
	ctx.CurrentBlock = exitBlock
	return voidVal
}

// IsTerminated checks whether the given basic block has a terminator instruction.
func blockIsTerminated(block *ir.Block) bool {
	if len(block.Insts) == 0 {
		return false
	}
	lastInst := block.Insts[len(block.Insts)-1]
	if term, ok := lastInst.(ir.Terminator); ok && term.Succs() != nil {
		return true
	}
	return false
}

// InstallBuiltinMethods generates and installs definitions for COOL’s built-in methods.
func (ctx *CodegenContext) InstallBuiltinMethods() {
	// --- Find or declare printf ---
	var printfFn *ir.Func
	for _, f := range ctx.Module.Funcs {
		if f.Name() == "printf" {
			printfFn = f
			break
		}
	}
	if printfFn == nil {
		// Declare printf with the prototype: i32 printf(i8*, ...)
		printfFn = ctx.Module.NewFunc("printf", types.I32, ir.NewParam("format", types.I8Ptr))
		// Mark the function type as variadic.
		if ptrType, ok := printfFn.Type().(*types.PointerType); ok {
			if funcType, ok := ptrType.ElemType.(*types.FuncType); ok {
				funcType.Variadic = true
			} else {
				panic("expected printf function type to be *types.FuncType")
			}
		} else {
			panic("expected printf function type to be a pointer")
		}
	}

// --- Define IO.out_string with unboxing using puts ---
// New prototype: %Class.IO* @IO.out_string(%Class.IO* %self, %Class.String* %x)
ioType := ctx.MapCoolTypeToLLVM("IO")
stringType := ctx.MapCoolTypeToLLVM("String")
outStrFn := ctx.Module.NewFunc("IO.out_string", ioType,
    ir.NewParam("self", ioType),
    ir.NewParam("x", stringType))
entryStr := outStrFn.NewBlock("entry")

// --- Declare puts if not already declared ---
var putsFn *ir.Func
for _, f := range ctx.Module.Funcs {
    if f.Name() == "puts" {
        putsFn = f
        break
    }
}
if putsFn == nil {
    putsFn = ctx.Module.NewFunc("puts", types.I32, ir.NewParam("str", types.I8Ptr))
}

// --- Unbox the String ---
// Get the element type (struct type) from the pointer type
stringPtrType := outStrFn.Params[1].Type().(*types.PointerType)
stringElemType := stringPtrType.ElemType

strValPtr := entryStr.NewGetElementPtr(
    stringElemType,
    outStrFn.Params[1],
    constant.NewInt(types.I32, 0),
    constant.NewInt(types.I32, 1),
)
strVal := entryStr.NewLoad(types.I8Ptr, strValPtr)

// --- Call puts with the unboxed string value ---
// puts already includes a newline, so no format string is needed
_ = entryStr.NewCall(putsFn, strVal)

// --- Return self as required by the COOL spec ---
entryStr.NewRet(outStrFn.Params[0])

	// --- Define IO.out_int with unboxing ---
	// New prototype: %Class.IO* @IO.out_int(%Class.IO* %self, %Class.Int* %x)
	outIntFn := ctx.Module.NewFunc("IO.out_int", ioType,
		ir.NewParam("self", ioType),
		ir.NewParam("x", types.NewPointer(ctx.LLVMClassTypes["Int"])))
	entryInt := outIntFn.NewBlock("entry")

	// --- Find (or create) the global format string for printing integers ---
	var globalIntFormat *ir.Global
	for _, g := range ctx.Module.Globals {
		if g.Name() == ".str.printf_int" {
			globalIntFormat = g
			break
		}
	}
	if globalIntFormat == nil {
		globalIntFormat = ctx.Module.NewGlobalDef(".str.printf_int", constant.NewCharArrayFromString("%d\n"))
	}
	fmtIntStr := entryInt.NewBitCast(globalIntFormat, types.I8Ptr)

	// --- Unbox the Int ---
	// Get the element type from the pointer type
	intPtrType := outIntFn.Params[1].Type().(*types.PointerType)
	intElemType := intPtrType.ElemType
	
	intValPtr := entryInt.NewGetElementPtr(
		intElemType,
		outIntFn.Params[1],
		constant.NewInt(types.I32, 0),
		constant.NewInt(types.I32, 1),
	)
	intVal := entryInt.NewLoad(types.I32, intValPtr)

	// --- Call printf with the unboxed integer value ---
	entryInt.NewCall(printfFn, fmtIntStr, intVal)

	// --- Return self as required by the COOL spec ---
	entryInt.NewRet(outIntFn.Params[0])

	// --- Define String.length method ---
	// Returns the length of a string as a boxed Int object
	lengthFn := ctx.Module.NewFunc("String.length", 
		types.NewPointer(ctx.LLVMClassTypes["Int"]),
		ir.NewParam("self", types.NewPointer(ctx.LLVMClassTypes["String"])))
	entryLength := lengthFn.NewBlock("entry")

	// --- Extract the string pointer ---
	// Get the element type from the pointer type
	stringSelfPtr := lengthFn.Params[0].Type().(*types.PointerType)
	stringSelfElemType := stringSelfPtr.ElemType
	
	strPtrPtr := entryLength.NewGetElementPtr(
		stringSelfElemType,
		lengthFn.Params[0],
		constant.NewInt(types.I32, 0),
		constant.NewInt(types.I32, 1),
	)
	strPtr := entryLength.NewLoad(types.I8Ptr, strPtrPtr)

	// --- Declare strlen if it doesn't exist ---
	var strlenFn *ir.Func
	for _, f := range ctx.Module.Funcs {
		if f.Name() == "strlen" {
			strlenFn = f
			break
		}
	}
	if strlenFn == nil {
		strlenFn = ctx.Module.NewFunc("strlen", types.I32, ir.NewParam("str", types.I8Ptr))
	}

	// --- Call strlen to get the length ---
	rawLength := entryLength.NewCall(strlenFn, strPtr)

	// --- Find or declare malloc ---
	var mallocFn *ir.Func
	for _, f := range ctx.Module.Funcs {
		if f.Name() == "malloc" {
			mallocFn = f
			break
		}
	}
	if mallocFn == nil {
		mallocFn = ctx.Module.NewFunc("malloc", types.I8Ptr, ir.NewParam("size", types.I32))
	}

	// --- Allocate a new Int object ---
	intObj := entryLength.NewCall(mallocFn, constant.NewInt(types.I32, 12)) // 8-byte pointer + 4-byte int
	intObjTyped := entryLength.NewBitCast(intObj, types.NewPointer(ctx.LLVMClassTypes["Int"]))

	// --- Set the vtable pointer ---
	intVTableName := "vtable_Int"
	var intVTable *ir.Global
	for _, g := range ctx.Module.Globals {
		if g.Name() == intVTableName {
			intVTable = g
			break
		}
	}
	if intVTable != nil {
		// Get the element type from the pointer type
		intObjPtrType := intObjTyped.Type().(*types.PointerType)
		intObjElemType := intObjPtrType.ElemType
		
		vtablePtr := entryLength.NewGetElementPtr(
			intObjElemType,
			intObjTyped,
			constant.NewInt(types.I32, 0),
			constant.NewInt(types.I32, 0),
		)
		vtableCast := entryLength.NewBitCast(intVTable, types.I8Ptr)
		entryLength.NewStore(vtableCast, vtablePtr)
	}

	// --- Store the string length in the Int object ---
	// Get the element type from the pointer type
	intObjPtrType := intObjTyped.Type().(*types.PointerType)
	intObjElemType := intObjPtrType.ElemType
	
	intLengthPtr := entryLength.NewGetElementPtr(
		intObjElemType,
		intObjTyped,
		constant.NewInt(types.I32, 0),
		constant.NewInt(types.I32, 1),
	)
	entryLength.NewStore(rawLength, intLengthPtr)

	// --- Return the Int object ---
	entryLength.NewRet(intObjTyped)

	// --- Define String.concat method ---
	// Concatenates this string with another and returns a new String object
	concatFn := ctx.Module.NewFunc("String.concat", 
		types.NewPointer(ctx.LLVMClassTypes["String"]),
		ir.NewParam("self", types.NewPointer(ctx.LLVMClassTypes["String"])),
		ir.NewParam("s", types.NewPointer(ctx.LLVMClassTypes["String"])))
	entryConcat := concatFn.NewBlock("entry")

	// --- Extract both string pointers ---
	// Get the element type for self string
	selfStrPtrType := concatFn.Params[0].Type().(*types.PointerType)
	selfStrElemType := selfStrPtrType.ElemType
	
	selfStrPtrPtr := entryConcat.NewGetElementPtr(
		selfStrElemType,
		concatFn.Params[0],
		constant.NewInt(types.I32, 0),
		constant.NewInt(types.I32, 1),
	)
	selfStrPtr := entryConcat.NewLoad(types.I8Ptr, selfStrPtrPtr)

	// Get the element type for other string
	otherStrPtrType := concatFn.Params[1].Type().(*types.PointerType)
	otherStrElemType := otherStrPtrType.ElemType
	
	otherStrPtrPtr := entryConcat.NewGetElementPtr(
		otherStrElemType,
		concatFn.Params[1],
		constant.NewInt(types.I32, 0),
		constant.NewInt(types.I32, 1),
	)
	otherStrPtr := entryConcat.NewLoad(types.I8Ptr, otherStrPtrPtr)

	// --- Calculate lengths of both strings ---
	selfLen := entryConcat.NewCall(strlenFn, selfStrPtr)
	otherLen := entryConcat.NewCall(strlenFn, otherStrPtr)

	// --- Calculate total length needed ---
	totalLen := entryConcat.NewAdd(selfLen, otherLen)
	bufSize := entryConcat.NewAdd(totalLen, constant.NewInt(types.I32, 1)) // +1 for null terminator

	// --- Allocate buffer for the concatenated string ---
	buffer := entryConcat.NewCall(mallocFn, bufSize)

	// --- Declare strcpy and strcat if they don't exist ---
	var strcpyFn *ir.Func
	for _, f := range ctx.Module.Funcs {
		if f.Name() == "strcpy" {
			strcpyFn = f
			break
		}
	}
	if strcpyFn == nil {
		strcpyFn = ctx.Module.NewFunc("strcpy", types.I8Ptr, 
			ir.NewParam("dest", types.I8Ptr), 
			ir.NewParam("src", types.I8Ptr))
	}

	var strcatFn *ir.Func
	for _, f := range ctx.Module.Funcs {
		if f.Name() == "strcat" {
			strcatFn = f
			break
		}
	}
	if strcatFn == nil {
		strcatFn = ctx.Module.NewFunc("strcat", types.I8Ptr, 
			ir.NewParam("dest", types.I8Ptr), 
			ir.NewParam("src", types.I8Ptr))
	}

	// --- Copy first string to buffer ---
	entryConcat.NewCall(strcpyFn, buffer, selfStrPtr)

	// --- Concatenate second string ---
	entryConcat.NewCall(strcatFn, buffer, otherStrPtr)

	// --- Create a new String object ---
	strObj := entryConcat.NewCall(mallocFn, constant.NewInt(types.I32, 16)) // 8-byte pointer + 8-byte string ptr
	strObjTyped := entryConcat.NewBitCast(strObj, types.NewPointer(ctx.LLVMClassTypes["String"]))

	// --- Set the vtable pointer ---
	strVTableName := "vtable_String"
	var strVTable *ir.Global
	for _, g := range ctx.Module.Globals {
		if g.Name() == strVTableName {
			strVTable = g
			break
		}
	}
	if strVTable != nil {
		// Get the element type for the string object
		strObjPtrType := strObjTyped.Type().(*types.PointerType)
		strObjElemType := strObjPtrType.ElemType
		
		vtablePtr := entryConcat.NewGetElementPtr(
			strObjElemType,
			strObjTyped,
			constant.NewInt(types.I32, 0),
			constant.NewInt(types.I32, 0),
		)
		vtableCast := entryConcat.NewBitCast(strVTable, types.I8Ptr)
		entryConcat.NewStore(vtableCast, vtablePtr)
	}

	// --- Store the concatenated string pointer ---
	// Get the element type for the string object
	strObjPtrType := strObjTyped.Type().(*types.PointerType)
	strObjElemType := strObjPtrType.ElemType
	
	strValPtr = entryConcat.NewGetElementPtr(
		strObjElemType,
		strObjTyped,
		constant.NewInt(types.I32, 0),
		constant.NewInt(types.I32, 1),
	)
	entryConcat.NewStore(buffer, strValPtr)

	// --- Return the new String object ---
	entryConcat.NewRet(strObjTyped)

	// --- Define Object.abort method ---
	// Prints an error message and exits the program
	objectType := ctx.MapCoolTypeToLLVM("Object")
	abortFn := ctx.Module.NewFunc("Object.abort", 
		types.Void, // Return type is void since it never returns
		ir.NewParam("self", objectType))
	entryAbort := abortFn.NewBlock("entry")

	// --- Find or create the global error message for abort ---
	var abortMsgGlobal *ir.Global
	for _, g := range ctx.Module.Globals {
		if g.Name() == "abort_msg" {
			abortMsgGlobal = g
			break
		}
	}
	if abortMsgGlobal == nil {
		abortMsg := constant.NewCharArrayFromString("ERROR: Program aborted\n")
		abortMsgGlobal = ctx.Module.NewGlobalDef("abort_msg", abortMsg)
	}

	// --- Find exit if already declared ---
	var exitFn *ir.Func
	for _, f := range ctx.Module.Funcs {
		if f.Name() == "exit" {
			exitFn = f
			break
		}
	}
	if exitFn == nil {
		exitFn = ctx.Module.NewFunc("exit", types.Void, ir.NewParam("code", types.I32))
	}

	// --- Print the error message ---
	msgPtr := entryAbort.NewBitCast(abortMsgGlobal, types.I8Ptr)
	entryAbort.NewCall(printfFn, msgPtr)

	// --- Exit with error code 1 ---
	entryAbort.NewCall(exitFn, constant.NewInt(types.I32, 1))

	// --- The function never returns ---
	entryAbort.NewUnreachable()
}


// First pass: allocate all attributes
func (ctx *CodegenContext) AllocateAttributes(attributes []*ast.Attribute) {
	for _, attr := range attributes {
		// Map the COOL type to an LLVM type
		attrType := ctx.MapCoolTypeToLLVM(attr.Type.GetValue())

		// Allocate space for the attribute
		attrPtr := ctx.CurrentBlock.NewAlloca(attrType)

		// Store the pointer in the symbol table
		ctx.LLVMSymbolTable[attr.Name.Value] = attrPtr
	}
}

func (ctx *CodegenContext) GenDefaultValue(typeName string) value.Value {
    switch typeName {
    case "Int":
        // Create a boxed Int with value 0
        return ctx.GenInt(0)
        
    case "Bool":
        // Create a boxed Bool with value false
        return ctx.GenBool(false)
        
    case "String":
        // Create a boxed String with empty value ""
        return ctx.GenString("zebra")
        
    default:
        // For class types, create an instance
        if constructor, ok := ctx.Constructors[typeName]; ok {
            // Allocate memory for the object
            classType := ctx.LLVMClassTypes[typeName]
            sizeVal := getSizeOf(classType)
            rawPtr := ctx.CurrentBlock.NewCall(ctx.getMallocFn(), sizeVal)
            objPtr := ctx.CurrentBlock.NewBitCast(rawPtr, types.NewPointer(classType))
            
            // Call the constructor
            ctx.CurrentBlock.NewCall(constructor, objPtr)
            return objPtr
        }
        
        // Fallback to null for unknown types
        llvmType := ctx.MapCoolTypeToLLVM(typeName)
        ptrType, ok := llvmType.(*types.PointerType)
        if !ok {
            panic(fmt.Sprintf("expected pointer type for type %s", typeName))
        }
        return constant.NewNull(ptrType)
    }
}

func (ctx *CodegenContext) getMallocFn() *ir.Func {
    for _, f := range ctx.Module.Funcs {
        if f.Name() == "malloc" {
            return f
        }
    }
    return ctx.Module.NewFunc("malloc", types.I8Ptr, ir.NewParam("size", types.I32))
}

// DeclareMethod declares the LLVM IR function for a given method without generating its body
func (ctx *CodegenContext) DeclareMethod(class *ast.Class, method *ast.Method) *ir.Func {
	// Map COOL types to LLVM types.
	// For SELF_TYPE in the return type, substitute with the current class.
	retCoolType := method.Return.Value
	if retCoolType == "SELF_TYPE" {
		retCoolType = class.Name.Value
	}
	retType := ctx.MapCoolTypeToLLVM(retCoolType)
	selfType := ctx.MapCoolTypeToLLVM(class.Name.Value)

	// Build the parameter list: self is always the first parameter.
	var params []*ir.Param
	selfParam := ir.NewParam("self", selfType)
	params = append(params, selfParam)
	for _, formal := range method.Formals {
		paramType := ctx.MapCoolTypeToLLVM(formal.Type.Value)
		param := ir.NewParam(formal.Name.Value, paramType)
		params = append(params, param)
	}

	funcName := fmt.Sprintf("%s.%s", class.Name.Value, method.Name.Value)
	fn := ctx.Module.NewFunc(funcName, retType, params...)

	// Store the function for later body generation
	if ctx.MethodFuncs == nil {
		ctx.MethodFuncs = make(map[string]*ir.Func)
	}
	ctx.MethodFuncs[funcName] = fn

	return fn
}

// GenMethodBody generates the body for a previously declared method
func (ctx *CodegenContext) GenMethodBody(class *ast.Class, method *ast.Method) {
	oldMethod := ctx.CurrentMethod
	ctx.CurrentMethod = method

	funcName := fmt.Sprintf("%s.%s", class.Name.Value, method.Name.Value)
	fn, exists := ctx.MethodFuncs[funcName]
	if !exists {
		panic(fmt.Sprintf("Method %s not declared", funcName))
	}

	entry := fn.NewBlock("entry")

	// Save the previous block and update context.
	oldBlock := ctx.CurrentBlock
	oldSelf := ctx.Self
	oldClass := ctx.CurrentClass

	ctx.CurrentBlock = entry
	ctx.Self = fn.Params[0]
	ctx.CurrentClass = class.Name.Value

	// Ensure self is a pointer type
	ptrType, ok := ctx.Self.Type().(*types.PointerType)
	if !ok {
		panic(fmt.Sprintf("expected pointer type for self in method %s.%s, got %T",
			class.Name.Value, method.Name.Value, ctx.Self.Type()))
	}

	// Make sure the element type is a struct and is not opaque
	structType, ok := ptrType.ElemType.(*types.StructType)
	if !ok {
		panic(fmt.Sprintf("expected struct type for self in method %s.%s, got %T",
			class.Name.Value, method.Name.Value, ptrType.ElemType))
	}

	if structType.Opaque {
		panic(fmt.Sprintf("struct type for %s is still opaque in method %s.%s",
			class.Name.Value, class.Name.Value, method.Name.Value))
	}

	// Save current symbol table
	oldSymbolTable := ctx.LLVMSymbolTable
	ctx.LLVMSymbolTable = make(map[string]value.Value)

	// Add formal parameters to symbol table
	ctx.LLVMSymbolTable["self"] = ctx.Self
	for i, formal := range method.Formals {
		ctx.LLVMSymbolTable[formal.Name.Value] = fn.Params[i+1]
	}

	// Populate the LLVM symbol table for attributes.
	// Assume getAttributesForClass returns attributes in order (inherited first).
	attrs := getAttributesForClass(ctx.Semant, class.Name.Value) // []AttributeInfo

	// Verify attribute count matches struct fields (minus vtable ptr)
	if len(attrs) != len(structType.Fields)-1 {
		panic(fmt.Sprintf("attribute count mismatch in %s: got %d attributes but struct has %d fields (including vtable)",
			class.Name.Value, len(attrs), len(structType.Fields)))
	}

	// In the LLVM struct, field 0 is the vtable, fields 1..n are the attributes.
	for i, attr := range attrs {
		if attr.Name.Value == "self" {
			continue
		}
		// Compute the pointer to the attribute.
		// Index i+1 because index 0 is reserved for the vtable pointer.
		attrIndex := int64(i + 1)

		// Create a GEP instruction with proper type checks
		ptr := ctx.CurrentBlock.NewGetElementPtr(
			structType,                            // Use the resolved struct type directly
			ctx.Self,                              // The pointer to the struct
			constant.NewInt(types.I32, 0),         // Dereference the pointer
			constant.NewInt(types.I32, attrIndex), // Field index
		)

		// Save the pointer in our LLVM symbol table.
		ctx.LLVMSymbolTable[attr.Name.Value] = ptr
	}

	result := ctx.GenExpr(method.BodyExpr)

	// Only add a return if the current block isn't already terminated
	if !blockIsTerminated(ctx.CurrentBlock) {
		ctx.CurrentBlock.NewRet(result)
	}

	// Restore context.
	ctx.CurrentBlock = oldBlock
	ctx.Self = oldSelf
	ctx.CurrentClass = oldClass
	ctx.CurrentMethod = oldMethod // Restore the previous method
	ctx.LLVMSymbolTable = oldSymbolTable
}

// GenMethod is the combined method for backward compatibility
func (ctx *CodegenContext) GenMethod(class *ast.Class, method *ast.Method) *ir.Func {
	fn := ctx.DeclareMethod(class, method)
	ctx.GenMethodBody(class, method)
	return fn
}

func (ctx *CodegenContext) AddRuntimeFunctions() {
	// Add the error message global for abort_case
	var caseAbortMsgGlobal *ir.Global
	for _, g := range ctx.Module.Globals {
		if g.Name() == "case_abort_msg" {
			caseAbortMsgGlobal = g
			break
		}
	}
	if caseAbortMsgGlobal == nil {
		caseAbortMsg := constant.NewCharArrayFromString("ERROR: Case match failed!\n")
		caseAbortMsgGlobal = ctx.Module.NewGlobalDef("case_abort_msg", caseAbortMsg)
	}

	// Find printf (which should already be declared from InstallBuiltinMethods)
	var printfFunc *ir.Func
	for _, f := range ctx.Module.Funcs {
		if f.Name() == "printf" {
			printfFunc = f
			break
		}
	}
	if printfFunc == nil {
		// This shouldn't happen as printf should be declared in InstallBuiltinMethods
		panic("printf function not found in module")
	}

	// Declare exit if not already declared
	var exitFunc *ir.Func
	for _, f := range ctx.Module.Funcs {
		if f.Name() == "exit" {
			exitFunc = f
			break
		}
	}
	if exitFunc == nil {
		exitFunc = ctx.Module.NewFunc("exit", types.Void, ir.NewParam("code", types.I32))
	}

	// Add instance_of implementation if not already defined
	var instOfFunc *ir.Func
	for _, f := range ctx.Module.Funcs {
		if f.Name() == "instance_of" {
			instOfFunc = f
			break
		}
	}
	if instOfFunc == nil {
		instOfFunc = ctx.Module.NewFunc("instance_of", types.I1,
			ir.NewParam("obj", types.I8Ptr),
			ir.NewParam("vtable", types.I8Ptr))

		entryBlock := instOfFunc.NewBlock("entry")
		// Get object's vtable pointer (first field of the object)
		objVtablePtr := entryBlock.NewBitCast(instOfFunc.Params[0], types.NewPointer(types.I8Ptr))
		objVtable := entryBlock.NewLoad(types.I8Ptr, objVtablePtr)
		// Compare with expected vtable
		result := entryBlock.NewICmp(enum.IPredEQ, objVtable, instOfFunc.Params[1])
		entryBlock.NewRet(result)
	}

	// Add abort_case implementation if not already defined
	var abortCaseFunc *ir.Func
	for _, f := range ctx.Module.Funcs {
		if f.Name() == "abort_case" {
			abortCaseFunc = f
			break
		}
	}
	if abortCaseFunc == nil {
		abortCaseFunc = ctx.Module.NewFunc("abort_case", types.Void)

		abortEntryBlock := abortCaseFunc.NewBlock("entry")
		// Print error message
		msgPtr := abortEntryBlock.NewBitCast(caseAbortMsgGlobal, types.I8Ptr)
		abortEntryBlock.NewCall(printfFunc, msgPtr)
		// Exit with code 1
		abortEntryBlock.NewCall(exitFunc, constant.NewInt(types.I32, 1))
		abortEntryBlock.NewRet(nil)
	}

	var divZeroMsgGlobal *ir.Global
	for _, g := range ctx.Module.Globals {
		if g.Name() == "div_zero_msg" {
			divZeroMsgGlobal = g
			break
		}
	}
	if divZeroMsgGlobal == nil {
		divZeroMsg := constant.NewCharArrayFromString("ERROR: Division by zero\n")
		divZeroMsgGlobal = ctx.Module.NewGlobalDef("div_zero_msg", divZeroMsg)
	}

}


func (ctx *CodegenContext) buildBaseVTables() {
	baseClasses := map[string]int{
		"Object": 1, // No methods
		"Int":    1, // No methods
		"Bool":   1, // No methods
		"String": 3, // No methods
		"IO":     3, // IO has 2 methods: out_int and out_string
		"Array":  1, // Array has 1 method: length
	}

	for className, methodCount := range baseClasses {
		vtableName := fmt.Sprintf("vtable_%s", className)

		// Create empty vtable if it doesn't exist
		exists := false
		for _, g := range ctx.Module.Globals {
			if g.Name() == vtableName {
				exists = true
				break
			}
		}

		if !exists {
			// Use the correct array size based on method count
			// Empty classes should have size 0, not 1
			size := methodCount
			if size == 0 {
				// Create an empty array for classes with no methods
				arrType := types.NewArray(0, types.I8Ptr)
				emptyArray := constant.NewArray(arrType) // No elements
				ctx.Module.NewGlobalDef(vtableName, emptyArray)
			} else {
				// Create array of the right size for classes with methods
				// Will be filled in later by BuildVTables()
				arrType := types.NewArray(uint64(size), types.I8Ptr)
				nullElements := make([]constant.Constant, size)
				for i := range nullElements {
					nullElements[i] = constant.NewNull(types.I8Ptr)
				}
				initializer := constant.NewArray(arrType, nullElements...)
				ctx.Module.NewGlobalDef(vtableName, initializer)
			}
		}
	}
}

// boxInt allocates a new Int object, calls its constructor, and stores the given i32 value.
func (ctx *CodegenContext) boxInt(val value.Value) value.Value {
	intType := ctx.LLVMClassTypes["Int"]

	// Allocate on heap instead of stack
	mallocSize := constant.NewInt(types.I32, 12) // Size of Int object (adjust if needed)
	// Look up (or declare) malloc.
	var mallocFn *ir.Func
	for _, f := range ctx.Module.Funcs {
		if f.Name() == "malloc" {
			mallocFn = f
			break
		}
	}
	if mallocFn == nil {
		mallocFn = ctx.Module.NewFunc("malloc", types.I8Ptr, ir.NewParam("size", types.I32))
	}
	malloc := ctx.CurrentBlock.NewCall(mallocFn, mallocSize)

	// Cast the malloc result to Int*
	objPtr := ctx.CurrentBlock.NewBitCast(malloc, types.NewPointer(intType))

	// Initialize the object
	ctor := ctx.Constructors["Int"]
	ctx.CurrentBlock.NewCall(ctor, objPtr)

	// Field index 1 holds the actual integer value
	fieldPtr := ctx.CurrentBlock.NewGetElementPtr(
		intType,
		objPtr,
		constant.NewInt(types.I32, 0),
		constant.NewInt(types.I32, 1),
	)
	ctx.CurrentBlock.NewStore(val, fieldPtr)

	return objPtr
}

// unboxInt loads the i32 value stored in the Int object.
func (ctx *CodegenContext) unboxInt(boxed value.Value) value.Value {
	intType := ctx.LLVMClassTypes["Int"]
	fieldPtr := ctx.CurrentBlock.NewGetElementPtr(
		intType,
		boxed,
		constant.NewInt(types.I32, 0),
		constant.NewInt(types.I32, 1),
	)
	return ctx.CurrentBlock.NewLoad(types.I32, fieldPtr)
}

// boxBool allocates a new Bool object, calls its constructor, and stores the given i1 value.
func (ctx *CodegenContext) boxBool(val value.Value) value.Value {
	boolType := ctx.LLVMClassTypes["Bool"]

	// Allocate on heap instead of stack (adjust size if needed)
	mallocSize := constant.NewInt(types.I32, 8) // Size of Bool object
	// Look up (or declare) malloc.
	var mallocFn *ir.Func
	for _, f := range ctx.Module.Funcs {
		if f.Name() == "malloc" {
			mallocFn = f
			break
		}
	}
	if mallocFn == nil {
		mallocFn = ctx.Module.NewFunc("malloc", types.I8Ptr, ir.NewParam("size", types.I32))
	}
	mallocCall := ctx.CurrentBlock.NewCall(mallocFn, mallocSize)

	// Cast the malloc result to Bool*
	objPtr := ctx.CurrentBlock.NewBitCast(mallocCall, types.NewPointer(boolType))

	// Initialize the object using its constructor.
	ctor := ctx.Constructors["Bool"]
	ctx.CurrentBlock.NewCall(ctor, objPtr)

	// Field index 1 holds the actual boolean value.
	fieldPtr := ctx.CurrentBlock.NewGetElementPtr(
		boolType,
		objPtr,
		constant.NewInt(types.I32, 0),
		constant.NewInt(types.I32, 1),
	)
	ctx.CurrentBlock.NewStore(val, fieldPtr)
	return objPtr
}

// getTypeOfValue determines the COOL type of a value
func (ctx *CodegenContext) getTypeOfValue(val value.Value) string {
	// We can use the pointer type to figure out the class type
	ptrType, ok := val.Type().(*types.PointerType)
	if !ok {
		panic("Expected pointer type in getTypeOfValue")
	}

	// Check if it's a pointer to a known class type
	structType, ok := ptrType.ElemType.(*types.StructType)
	if !ok {
		panic("Expected struct type in getTypeOfValue")
	}

	// Determine the type based on the struct name
	structName := structType.Name()
	if strings.Contains(structName, "Class.Int") {
		return "Int"
	} else if strings.Contains(structName, "Class.String") {
		return "String"
	} else if strings.Contains(structName, "Class.Bool") {
		return "Bool"
	} else {
		// Default to the class name or Object
		parts := strings.Split(structName, ".")
		if len(parts) > 1 {
			return parts[1]
		}
		return "Object"
	}
}

// extractStringPtr gets the char* pointer from a String object
func (ctx *CodegenContext) extractStringPtr(strObj value.Value) value.Value {
	// Get the String class type
	strType := ctx.LLVMClassTypes["String"]

	// Cast to the right pointer type if needed
	var stringPtr value.Value = strObj
	if ptr, ok := strObj.Type().(*types.PointerType); ok {
		if ptr.ElemType != strType {
			stringPtr = ctx.CurrentBlock.NewBitCast(strObj, types.NewPointer(strType))
		}
	}

	// Get the pointer to the char* field (index 1 in the String struct)
	charPtrPtr := ctx.CurrentBlock.NewGetElementPtr(
		strType,
		stringPtr,
		constant.NewInt(types.I32, 0),
		constant.NewInt(types.I32, 1),
	)

	// Load the char* pointer
	charPtr := ctx.CurrentBlock.NewLoad(types.I8Ptr, charPtrPtr)
	return charPtr
}

// unboxBool extracts the boolean value from a Bool object
func (ctx *CodegenContext) unboxBool(boolObj value.Value) value.Value {
	// Similar to unboxInt but for Bool
	boolType := ctx.LLVMClassTypes["Bool"]

	// Cast to the right pointer type if needed
	var boolPtr value.Value = boolObj
	if ptr, ok := boolObj.Type().(*types.PointerType); ok {
		if ptr.ElemType != boolType {
			boolPtr = ctx.CurrentBlock.NewBitCast(boolObj, types.NewPointer(boolType))
		}
	}

	// Get the pointer to the boolean value field (index 1 in the Bool struct)
	fieldPtr := ctx.CurrentBlock.NewGetElementPtr(
		boolType,
		boolPtr,
		constant.NewInt(types.I32, 0),
		constant.NewInt(types.I32, 1),
	)

	// Load the boolean value
	return ctx.CurrentBlock.NewLoad(types.I1, fieldPtr)
}

func (ctx *CodegenContext) GenArrayLiteral(expr *ast.ArrayLiteral) value.Value {
	// Get the element type
	elemTypeStr := expr.Type.ElementType.Value
	// All types in COOL are objects, so we need the corresponding class type
	if classType, exists := ctx.LLVMClassTypes[elemTypeStr]; exists {
		elemType := classType
		fmt.Println("elemType", elemType)
	} else {
		panic(fmt.Sprintf("Unknown type: %s", elemTypeStr))
	}

	// All objects are pointers to their respective class structures
	// So we'll store pointers in our array, not the objects themselves
	ptrSize := 8 // Size of a pointer (8 bytes on 64-bit systems)

	// Generate code for size expression
	sizeExpr := ctx.GenExpr(expr.Size)
	size := ctx.unboxInt(sizeExpr)
	// Look up (or declare) malloc.
	var mallocFn *ir.Func
	for _, f := range ctx.Module.Funcs {
		if f.Name() == "malloc" {
			mallocFn = f
			break
		}
	}
	if mallocFn == nil {
		mallocFn = ctx.Module.NewFunc("malloc", types.I8Ptr, ir.NewParam("size", types.I32))
	}

	// Allocate Array object
	arrayType := ctx.LLVMClassTypes["Array"]
	arrayObj := ctx.CurrentBlock.NewCall(mallocFn,
		constant.NewInt(types.I32, 16)) // Size of Array struct
	arrayPtr := ctx.CurrentBlock.NewBitCast(arrayObj, types.NewPointer(arrayType))

	// Initialize Array object
	ctx.CurrentBlock.NewCall(ctx.Constructors["Array"], arrayPtr)

	// Store size in the Array object
	lengthPtr := ctx.CurrentBlock.NewGetElementPtr(arrayType, arrayPtr,
		constant.NewInt(types.I32, 0), constant.NewInt(types.I32, 1))
	ctx.CurrentBlock.NewStore(size, lengthPtr)

	// Calculate total size needed for pointers to elements
	totalSizeVal := ctx.CurrentBlock.NewMul(size, constant.NewInt(types.I32, int64(ptrSize)))

	// Allocate memory for element pointers (not elements themselves)
	elemMem := ctx.CurrentBlock.NewCall(mallocFn, totalSizeVal)

	// Store elements pointer in Array object
	elementsPtr := ctx.CurrentBlock.NewGetElementPtr(arrayType, arrayPtr,
		constant.NewInt(types.I32, 0), constant.NewInt(types.I32, 2))
	ctx.CurrentBlock.NewStore(elemMem, elementsPtr)

	// Initialize all elements to null (default value)
	nullValue := constant.NewNull(types.I8Ptr)

	// Create a loop to initialize all elements to null
	fn := ctx.CurrentBlock.Parent
	condBlock := fn.NewBlock("array_init_cond")
	bodyBlock := fn.NewBlock("array_init_body")
	exitBlock := fn.NewBlock("array_init_exit")

	// Initialize loop counter
	counterAlloca := ctx.CurrentBlock.NewAlloca(types.I32)
	ctx.CurrentBlock.NewStore(constant.NewInt(types.I32, 0), counterAlloca)
	ctx.CurrentBlock.NewBr(condBlock)

	// Condition block
	ctx.CurrentBlock = condBlock
	counter := ctx.CurrentBlock.NewLoad(types.I32, counterAlloca)
	cond := ctx.CurrentBlock.NewICmp(enum.IPredSLT, counter, size)
	ctx.CurrentBlock.NewCondBr(cond, bodyBlock, exitBlock)

	// Body block
	ctx.CurrentBlock = bodyBlock
	counter = ctx.CurrentBlock.NewLoad(types.I32, counterAlloca)
	elemAddr := ctx.CurrentBlock.NewGetElementPtr(types.I8Ptr,
		ctx.CurrentBlock.NewBitCast(elemMem, types.NewPointer(types.I8Ptr)), counter)
	ctx.CurrentBlock.NewStore(nullValue, elemAddr)

	// Increment counter
	nextCounter := ctx.CurrentBlock.NewAdd(counter, constant.NewInt(types.I32, 1))
	ctx.CurrentBlock.NewStore(nextCounter, counterAlloca)
	ctx.CurrentBlock.NewBr(condBlock)

	// Exit block
	ctx.CurrentBlock = exitBlock

	return arrayPtr
}

func (ctx *CodegenContext) GenArrayAccess(expr *ast.ArrayAccess) value.Value {
	arrayExpr := ctx.GenExpr(expr.Array)
    
    // Generate code for index expression
    indexExpr := ctx.GenExpr(expr.Index)
    index := ctx.unboxInt(indexExpr)
    
	// Get array type
	arrayType := ctx.LLVMClassTypes["Array"]

	// Get array length
	lengthPtr := ctx.CurrentBlock.NewGetElementPtr(arrayType, arrayExpr,
		constant.NewInt(types.I32, 0), constant.NewInt(types.I32, 1))
	length := ctx.CurrentBlock.NewLoad(types.I32, lengthPtr)

	// Bounds check: index >= 0 && index < length
	isNegative := ctx.CurrentBlock.NewICmp(enum.IPredSLT, index, constant.NewInt(types.I32, 0))
	isTooLarge := ctx.CurrentBlock.NewICmp(enum.IPredSGE, index, length)
	isOutOfBounds := ctx.CurrentBlock.NewOr(isNegative, isTooLarge)

	// Create unique block names using the pointer address of the expression
	uniqueID := fmt.Sprintf("%p", expr)
	fn := ctx.CurrentBlock.Parent
	okBlock := fn.NewBlock(fmt.Sprintf("array_access_ok_%s", uniqueID))
	errorBlock := fn.NewBlock(fmt.Sprintf("array_access_error_%s", uniqueID))

	ctx.CurrentBlock.NewCondBr(isOutOfBounds, errorBlock, okBlock)

	// Error block: print error message and abort
	ctx.CurrentBlock = errorBlock

	// Get or create the error message global
	var boundsErrorMsg *ir.Global
	for _, g := range ctx.Module.Globals {
		if g.Name() == "array_bounds_error" {
			boundsErrorMsg = g
			break
		}
	}
	if boundsErrorMsg == nil {
		errorMsg := constant.NewCharArrayFromString("ERROR: Array index out of bounds\n")
		boundsErrorMsg = ctx.Module.NewGlobalDef("array_bounds_error", errorMsg)
	}

	// Print error message
	var printf *ir.Func
	for _, f := range ctx.Module.Funcs {
		if f.Name() == "printf" {
			printf = f
			break
		}
	}
	if printf == nil {
		printf = ctx.Module.NewFunc("printf", types.I32, ir.NewParam("format", types.I8Ptr))
	}
	msgPtr := ctx.CurrentBlock.NewBitCast(boundsErrorMsg, types.I8Ptr)
	ctx.CurrentBlock.NewCall(printf, msgPtr)

	// Exit with error code
	var exit *ir.Func
	for _, f := range ctx.Module.Funcs {
		if f.Name() == "exit" {
			exit = f
			break
		}
	}
	if exit == nil {
		exit = ctx.Module.NewFunc("exit", types.Void, ir.NewParam("code", types.I32))
	}
	ctx.CurrentBlock.NewCall(exit, constant.NewInt(types.I32, 1))
	ctx.CurrentBlock.NewUnreachable()

	// OK block: perform the array access
	ctx.CurrentBlock = okBlock
    
    // Get elements pointer
    elementsPtr := ctx.CurrentBlock.NewGetElementPtr(arrayType, arrayExpr,
        constant.NewInt(types.I32, 0), constant.NewInt(types.I32, 2))
    elements := ctx.CurrentBlock.NewLoad(types.I8Ptr, elementsPtr)
    
    // Cast to pointer to pointer, as we're storing object pointers
    elemPtrPtr := ctx.CurrentBlock.NewBitCast(elements, types.NewPointer(types.I8Ptr))
    
    // Get the pointer to the element at the specified index
    elemPtr := ctx.CurrentBlock.NewGetElementPtr(types.I8Ptr, elemPtrPtr, index)
    
    // Load the object pointer at that position
    objPtr := ctx.CurrentBlock.NewLoad(types.I8Ptr, elemPtr)
    
    // For simplicity, always treat array elements as Int
    intType := ctx.LLVMClassTypes["Int"]
    
    // Cast to Int* type - added a double cast to ensure the types match perfectly
    typedPtr := ctx.CurrentBlock.NewBitCast(objPtr, types.NewPointer(intType))
    
    // Return the typed pointer
    return typedPtr
}

func (ctx *CodegenContext) GenArrayAssignment(expr *ast.AssignExpr) value.Value {
	// Cast the left expression to ArrayAccess
	arrayAccess, ok := expr.LeftExpr.(*ast.ArrayAccess)
    if !ok {
        panic("Expected array access in array assignment")
    }
    
    // Generate code for array expression
    arrayExpr := ctx.GenExpr(arrayAccess.Array)
    
    // Generate code for index expression
    indexExpr := ctx.GenExpr(arrayAccess.Index)
    index := ctx.unboxInt(indexExpr)
    
    // Generate the value to assign
    value := ctx.GenExpr(expr.Value)
    
    // Ensure the value is properly cast to an Int* if it's from an array access
    if _, ok := expr.Value.(*ast.ArrayAccess); ok {
        // Since we only support Array[Int], always cast to Int*
        intType := ctx.LLVMClassTypes["Int"]
        value = ctx.CurrentBlock.NewBitCast(value, types.NewPointer(intType))
    }
    
    // Get array type
    arrayType := ctx.LLVMClassTypes["Array"]
    
    // Get array length
    lengthPtr := ctx.CurrentBlock.NewGetElementPtr(arrayType, arrayExpr,
        constant.NewInt(types.I32, 0), constant.NewInt(types.I32, 1))
    length := ctx.CurrentBlock.NewLoad(types.I32, lengthPtr)

	// Bounds check: index >= 0 && index < length
	isNegative := ctx.CurrentBlock.NewICmp(enum.IPredSLT, index, constant.NewInt(types.I32, 0))
	isTooLarge := ctx.CurrentBlock.NewICmp(enum.IPredSGE, index, length)
	isOutOfBounds := ctx.CurrentBlock.NewOr(isNegative, isTooLarge)

	// Create unique block names using the pointer address of the expression
	uniqueID := fmt.Sprintf("%p", expr)
	fn := ctx.CurrentBlock.Parent
	okBlock := fn.NewBlock(fmt.Sprintf("array_assign_ok_%s", uniqueID))
	errorBlock := fn.NewBlock(fmt.Sprintf("array_assign_error_%s", uniqueID))

	ctx.CurrentBlock.NewCondBr(isOutOfBounds, errorBlock, okBlock)

	// Error block: print error message and abort
	ctx.CurrentBlock = errorBlock

	// Get or create the error message global
	var boundsErrorMsg *ir.Global
	for _, g := range ctx.Module.Globals {
		if g.Name() == "array_bounds_error" {
			boundsErrorMsg = g
			break
		}
	}
	if boundsErrorMsg == nil {
		errorMsg := constant.NewCharArrayFromString("ERROR: Array index out of bounds\n")
		boundsErrorMsg = ctx.Module.NewGlobalDef("array_bounds_error", errorMsg)
	}

	// Print error message
	var printf *ir.Func
	for _, f := range ctx.Module.Funcs {
		if f.Name() == "printf" {
			printf = f
			break
		}
	}
	if printf == nil {
		printf = ctx.Module.NewFunc("printf", types.I32, ir.NewParam("format", types.I8Ptr))
	}
	msgPtr := ctx.CurrentBlock.NewBitCast(boundsErrorMsg, types.I8Ptr)
	ctx.CurrentBlock.NewCall(printf, msgPtr)

	// Exit with error code
	var exit *ir.Func
	for _, f := range ctx.Module.Funcs {
		if f.Name() == "exit" {
			exit = f
			break
		}
	}
	if exit == nil {
		exit = ctx.Module.NewFunc("exit", types.Void, ir.NewParam("code", types.I32))
	}
	ctx.CurrentBlock.NewCall(exit, constant.NewInt(types.I32, 1))
	ctx.CurrentBlock.NewUnreachable()

	ctx.CurrentBlock = okBlock
    
    // Get elements pointer
    elementsPtr := ctx.CurrentBlock.NewGetElementPtr(arrayType, arrayExpr,
        constant.NewInt(types.I32, 0), constant.NewInt(types.I32, 2))
    elements := ctx.CurrentBlock.NewLoad(types.I8Ptr, elementsPtr)
    
    // Cast to pointer to pointer, as we're storing object pointers
    elemPtrPtr := ctx.CurrentBlock.NewBitCast(elements, types.NewPointer(types.I8Ptr))
    
    // Get the pointer to the element at the specified index
    elemPtr := ctx.CurrentBlock.NewGetElementPtr(types.I8Ptr, elemPtrPtr, index)
    
    // Cast the value to a generic object pointer (i8*)
    objPtr := ctx.CurrentBlock.NewBitCast(value, types.I8Ptr)
    
    // Store the object pointer at that position
    ctx.CurrentBlock.NewStore(objPtr, elemPtr)
    
    // Return the assigned value
    return value
}

// Define Array class structure
func (ctx *CodegenContext) DefineArrayClass() {
    // An Array has: vtable pointer, length, and element pointer
    arrayStructType := types.NewStruct(
        types.I8Ptr,     // vtable pointer
        types.I32,       // length
        types.I8Ptr,      // pointer to elements (void*)
    )
    
    // Add to LLVM class types
    ctx.Module.NewTypeDef("Class.Array", arrayStructType)
    ctx.LLVMClassTypes["Array"] = arrayStructType
    
    // Define Array vtable
    vtableName := "vtable_Array"
    vtableArrayType := types.NewArray(1, types.I8Ptr)
    emptyArray := constant.NewArray(vtableArrayType, nil)
    
    // Check if the vtable global already exists
    var vtableGlobal *ir.Global
    for _, g := range ctx.Module.Globals {
        if g.Name() == vtableName {
            vtableGlobal = g
            break
        }
    }
    
    // Create or update the vtable
    if vtableGlobal == nil {
        vtableGlobal = ctx.Module.NewGlobalDef(vtableName, emptyArray)
        vtableGlobal.Immutable = true
    } else {
        vtableGlobal.Init = emptyArray
    }
    
    // Define Array.init method
    initFunc := ctx.Module.NewFunc("Array.init", types.NewPointer(arrayStructType),
        ir.NewParam("self", types.NewPointer(arrayStructType)))
    
    block := initFunc.NewBlock("")
    
    // Set vtable pointer
    vtablePtr := block.NewGetElementPtr(arrayStructType, initFunc.Params[0], 
        constant.NewInt(types.I32, 0), constant.NewInt(types.I32, 0))
    vtable := block.NewBitCast(vtableGlobal, types.I8Ptr)
    block.NewStore(vtable, vtablePtr)
    
    // Initialize length to 0
    lengthPtr := block.NewGetElementPtr(arrayStructType, initFunc.Params[0],
        constant.NewInt(types.I32, 0), constant.NewInt(types.I32, 1))
    block.NewStore(constant.NewInt(types.I32, 0), lengthPtr)
    
    // Initialize elements pointer to null
    elementsPtr := block.NewGetElementPtr(arrayStructType, initFunc.Params[0],
        constant.NewInt(types.I32, 0), constant.NewInt(types.I32, 2))
    block.NewStore(constant.NewNull(types.I8Ptr), elementsPtr)
    
    block.NewRet(initFunc.Params[0])
    
    // Add to constructors
    ctx.Constructors["Array"] = initFunc
}
