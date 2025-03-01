package semant

import (
	"compilerProject/lexer"
	"compilerProject/parser/ast"
	"fmt"
    "strings"
)

type SymbolTable struct {
	objectEnv    map[string]*ObjectEntry // Object environment: O(v) = T
	parent       *SymbolTable            // Parent scope (for inheritance)
	currentClass string                  // Track the current class for SELF_TYPE
	Methods      map[string]*MethodEntry // Methods defined in this class
}

type ObjectEntry struct {
	Type   string
	Parent string       // Name of the parent class (e.g., "Object" for most classes)
	Scope  *SymbolTable // Optional: Only used for classes
	Value  string       // Default value for primitive types (e.g., "0" for Int, `""` for String)
	Class  *ast.Class
}

type MethodEntry struct {
	Signature *ast.Method // The method signature (name, formals, return type)
}

func (st *SymbolTable) AddObject(name string, typ string) {
	st.objectEnv[name] = &ObjectEntry{Type: typ}
}

func (st *SymbolTable) AddClass(name string, parent string, scope *SymbolTable, cls *ast.Class) {
	entry := &ObjectEntry{
		Type:   "Class",
		Parent: parent,
		Scope:  scope,
		Class:  cls,
	}
	st.objectEnv[name] = entry
}

func newObjectIdentifier(value string) *ast.ObjectIdentifier {
	return &ast.ObjectIdentifier{
		Token: lexer.Token{Type: lexer.OBJECTID, Literal: value}, // Replace `lexer.IDENT` with the correct token type
		Value: value,
	}
}

func newTypeIdentifier(value string) *ast.TypeIdentifier {
	return &ast.TypeIdentifier{
		Token: lexer.Token{Type: lexer.TYPEID, Literal: value},
		Value: value,
	}
}

func (st *SymbolTable) SetParent(parentScope *SymbolTable) {
	st.parent = parentScope
	// Inherit attributes
	for name, entry := range parentScope.objectEnv {
		if _, exists := st.objectEnv[name]; !exists {
			st.objectEnv[name] = entry
		}
	}
}

func (st *SymbolTable) AddMethod(methodName string, method *ast.Method) {
	if st.Methods == nil {
		st.Methods = make(map[string]*MethodEntry)
	}
	st.Methods[methodName] = &MethodEntry{Signature: method}
}

func signaturesMatch(m1, m2 *ast.Method) bool {

	if m1.Name.Value != m2.Name.Value {
		return false
	}
	// Compare return types and parameter lists
	if m1.Return.Value != m2.Return.Value {
		return false
	}
	if len(m1.Formals) != len(m2.Formals) {
		return false
	}
	for i := range m1.Formals {
		if m1.Formals[i].Type.Value != m2.Formals[i].Type.Value {
			return false
		}
	}
	return true
}

func (st *SymbolTable) LookupObject(name string) (*ObjectEntry, bool) {
	// First, check if the current scope defines the variable.
	if entry, exists := st.objectEnv[name]; exists {
		return entry, true
	}
	// If not found, recursively check the parent scope (if any).
	if st.parent != nil {
		return st.parent.LookupObject(name)
	}
	// Not found in the current or any parent scope.
	return nil, false
}

func (st *SymbolTable) LookupMethod(class string, methodName string) (*MethodEntry, bool) {
    visited := make(map[string]bool)
	for currentClass := class; currentClass != "Global"; {
		if visited[currentClass] {
			// Cycle detected; break to avoid infinite loop.
			break
		}
		visited[currentClass] = true

		if classEntry, exists := st.objectEnv[currentClass]; exists {
			// Look for the method in the current class's scope.
			if method, exists := classEntry.Scope.Methods[methodName]; exists {
				return method, true
			}
			// If the parent is empty or the same as the current class, break.
			if classEntry.Parent == "" || classEntry.Parent == currentClass {
				break
			}
			// Move to the parent class.
			currentClass = classEntry.Parent
		} else {
			// Class not found in the symbol table.
			return nil, false
		}
	}
	// Method not found in the hierarchy.
	return nil, false
}

func PrintSymbolTable(st *SymbolTable, indent string) {
	fmt.Printf("%sSymbol Table:\n", indent)
	fmt.Printf("%s  Object Environment:\n", indent)
	for name, entry := range st.objectEnv {
		fmt.Printf("%s    %s: Type=%s, Parent=%s\n", indent, name, entry.Type, entry.Parent)
		if entry.Scope != nil {
			PrintSymbolTable(entry.Scope, indent+"      ") // Recursively print nested scopes
		}
	}

	fmt.Printf("%s  Method Environment:\n", indent)
	for _, methods := range st.Methods {
		fmt.Printf("%s    Method Return Type: %+v\n", indent, methods.Signature.Return.Value)

	}
}

func NewSymbolTable(parent *SymbolTable, currentClass string) *SymbolTable {
	return &SymbolTable{
		objectEnv:    make(map[string]*ObjectEntry),
		Methods:      make(map[string]*MethodEntry),
		parent:       parent,
		currentClass: currentClass,
	}
}

type SemanticAnalyser struct {
	globalSymbolTable *SymbolTable
	classHierarchy    map[string]string // child -> parent
	errors            []string
}

// define a function for semantic analyser that will return global symbol table
func (sa *SemanticAnalyser) GlobalSymbolTable() *SymbolTable {
	return sa.globalSymbolTable
}

func (sa *SemanticAnalyser) ClassHierarchy() map[string]string {
	return sa.classHierarchy
}

func NewSemanticAnalyser() *SemanticAnalyser {
	return &SemanticAnalyser{
		globalSymbolTable: NewSymbolTable(nil, "Global"),
		errors:            []string{},
	}
}

func (sa *SemanticAnalyser) Errors() []string {
	return sa.errors
}

func (sa *SemanticAnalyser) Analyze(program *ast.Program) {
	mainFound := false

	// Set to track class names and detect duplicates
	classNames := make(map[string]bool)

	// 1. Check for the existence of the Main class and its main method
	for _, class := range program.Classes {
		// Check for duplicate class names
		if _, exists := classNames[class.Name.Value]; exists {
			sa.errors = append(sa.errors, fmt.Sprintf("duplicate class definition: %s", class.Name.Value))
			continue // Skip further processing for this class
		}
		classNames[class.Name.Value] = true

		// Check for the Main class and its main method
		if class.Name.Value == "Main" {
			mainFound = true

			// Check for the main method in the Main class
			hasMainMethod := false
			for _, feature := range class.Features {
				if method, ok := feature.(*ast.Method); ok && method.Name.Value == "main" {
					hasMainMethod = true
					break
				}
			}
			if !hasMainMethod {
				sa.errors = append(sa.errors, "Main class must have a main method")
			}
		}
	}

	// Ensure the program has a Main class
	if !mainFound {
		sa.errors = append(sa.errors, "Program must have a Main class")
	}

	// 2. Build the class hierarchy
	sa.BuildClassHierarchy(program)
	// 3. Validate class inheritance rules
	for _, class := range program.Classes {
		sa.validateClassInheritance(class)
	}

	// 4. Build symbol tables for classes and features
	sa.buildClassesSymboltables(program) // Updated to match the new SymbolTable structure

	// 5. Perform type checking
	sa.typeCheck(program) // Updated to match the new SymbolTable structure
}

func (sa *SemanticAnalyser) BuildClassHierarchy(prog *ast.Program) {
	// Build a set of defined class names (both built-in and user-defined).
	defined := make(map[string]bool)
	// Add built-in classes.
	defined["Object"] = true
	defined["IO"] = true
	defined["Int"] = true
	defined["String"] = true
	defined["Bool"] = true

	// Add user-defined classes.
	for _, class := range prog.Classes {
		defined[class.Name.Value] = true
	}

	// Initialize the hierarchy map.
	sa.classHierarchy = make(map[string]string)

	// Process each class from the program.
	for _, class := range prog.Classes {
		childName := class.Name.Value
		var parentName string

		// If a parent is specified, use its name; otherwise default to "Object".
		if class.Parent != nil && class.Parent.Value != "" {
			parentName = class.Parent.Value
			// Check if the parent's type exists.
			if !defined[parentName] {
				sa.errors = append(sa.errors,
					fmt.Sprintf("class %s inherits from non-existent class %s", childName, parentName))
				// Fall back to Object to allow further checks.
				parentName = "Object"
			}
		} else {
			parentName = "Object"
		}

		// Special case: Object is the root.
		if childName == "Object" {
			parentName = "Object"
		}

		// Disallow inheriting from disallowed built-in types.
		if childName != "Object" && (parentName == "Int" || parentName == "Bool" || parentName == "String") {
			sa.errors = append(sa.errors,
				fmt.Sprintf("class %s cannot inherit from %s", childName, parentName))
			parentName = "Object"
		}

		// Record the inheritance mapping.
		sa.classHierarchy[childName] = parentName
	}

	// Also explicitly set built-in mappings.
	sa.classHierarchy["String"] = "Object"
	sa.classHierarchy["Int"] = "Object"
	sa.classHierarchy["Bool"] = "Object"
	sa.classHierarchy["IO"] = "Object"

	// Check for circular inheritance.
	for className := range sa.classHierarchy {
		seen := make(map[string]bool)
		current := className
		for {
			if seen[current] {
				sa.errors = append(sa.errors,
					fmt.Sprintf("circular inheritance detected involving class %s", className))
				break
			}
			seen[current] = true
			parent, exists := sa.classHierarchy[current]
			if !exists || parent == current || parent == "Object" {
				break
			}
			current = parent
		}
	}
}

func (c *SymbolTable) ObjectEnv() map[string]*ObjectEntry {
	return c.objectEnv
}

func (sa *SemanticAnalyser) typeCheck(program *ast.Program) {
	for _, class := range program.Classes {
		// Retrieve the class entry from the global symbol table.
		classEntry, ok := sa.globalSymbolTable.objectEnv[class.Name.Value]
		if !ok {
			sa.errors = append(sa.errors, fmt.Sprintf("Class %s not found in global symbol table", class.Name.Value))
			continue
		}
		st := classEntry.Scope
		if st == nil {
			sa.errors = append(sa.errors, fmt.Sprintf("Symbol table for class %s is nil", class.Name.Value))
			continue
		}
		st.currentClass = class.Name.Value
		sa.typeCheckClass(class, st)
	}
}

func (sa *SemanticAnalyser) typeCheckClass(cls *ast.Class, st *SymbolTable) {
	for _, feature := range cls.Features {
		switch f := feature.(type) {
		case *ast.Attribute:
			sa.typeCheckAttribute(f, st)
		case *ast.Method:
			sa.typeCheckMethod(f, st)
		}
	}
}

func (sa *SemanticAnalyser) typeCheckAttribute(attribute *ast.Attribute, st *SymbolTable) {
	if attribute.Init != nil {
		expressionType := sa.GetExpressionType(attribute.Init, st)
		if !sa.isTypeConformant(expressionType, attribute.Type.Value) {
			sa.errors = append(sa.errors, fmt.Sprintf("attribute %s cannot be of type %s, expected %s",
				attribute.Name.Value, expressionType, attribute.Type.Value))
		}
	}
}

func (sa *SemanticAnalyser) typeCheckMethod(method *ast.Method, st *SymbolTable) {

	// Create a new scope for the method, extending the current class environment.
	methodScope := NewSymbolTable(st, st.currentClass)

	// Add binding for self. Assume st.CurrentClass holds the current class's name.
	methodScope.AddObject("self", st.currentClass)

	// Add formal parameters to the method scope.
	for _, formal := range method.Formals {
		// Optionally, check that no formal is named "self".
		if formal.Name.Value == "self" {
			sa.errors = append(sa.errors, fmt.Sprintf("formal parameter 'self' is not allowed in method %s", method.Name.Value))
			continue
		}
		if _, ok := methodScope.LookupObject(formal.Name.Value); ok {
			sa.errors = append(sa.errors, fmt.Sprintf("argument %s in method %s is already defined",
				formal.Name.Value, method.Name.Value))
			continue
		}
		methodScope.AddObject(formal.Name.Value, formal.Type.Value)
	}

	// Determine the effective declared return type.
	expectedReturnType := method.Return.Value
	if expectedReturnType == "SELF_TYPE" {
		// If the declared return type is SELF_TYPE, it should be replaced by the current class type.
		expectedReturnType = st.currentClass
	}

	// Check the method body's type against the expected return type.
	methodBodyType := sa.GetExpressionType(method.BodyExpr, methodScope)
	if !sa.isTypeConformant(methodBodyType, expectedReturnType) {
		sa.errors = append(sa.errors, fmt.Sprintf("method %s is expected to return %s, found %s",
			method.Name.Value, expectedReturnType, methodBodyType))
	}
}

func (sa *SemanticAnalyser) isTypeConformant(subType, superType string) bool {
	if subType == superType {
		return true
	}
	current := subType
	for {
		parent, exists := sa.classHierarchy[current]
		if !exists || parent == current {
			return false
		}
		if parent == superType {
			return true
		}
		current = parent
	}
}

func (sa *SemanticAnalyser) validateClassInheritance(cls *ast.Class) {
	// Check for illegal parent classes
	if cls.Parent != nil {
		switch cls.Parent.Value {
		case "Int", "Bool", "String":
			sa.errors = append(sa.errors,
				fmt.Sprintf("class %s cannot inherit from %s",
					cls.Name.Value, cls.Parent.Value))
		}
	}

	// Check for inheritance cycles
	current := cls.Name.Value
	seen := make(map[string]bool)
	for current != "" && current != "Object" {
		if seen[current] {
			sa.errors = append(sa.errors,
				fmt.Sprintf("inheritance cycle detected involving class %s", current))
			break
		}
		seen[current] = true
		current = sa.classHierarchy[current]
	}
}

func (sa *SemanticAnalyser) GetExpressionType(expression ast.Expression, st *SymbolTable) string {
	switch e := expression.(type) {
	case *ast.IntegerLiteral:
		return "Int"
	case *ast.StringLiteral:
		return "String"
	case *ast.BooleanLiteral:
		return "Bool"
	case *ast.Block:
		return sa.getBlockExpressionType(e, st)
	case *ast.IfExpression:
		return sa.getIfExpressionType(e, st)
	case *ast.WhileExpression:
		return sa.getWhileExpressionType(e, st)
	case *ast.NewExpression:
		return sa.GetNewExpressionType(e, st)
	case *ast.LetExpression:
		return sa.GetLetExpressionType(e, st)
	case *ast.AssignExpr:
		return sa.GetAssignmentExpressionType(e, st)
	case *ast.UnaryExpression:
		return sa.GetUnaryExpressionType(e, st)
	case *ast.InfixExpression:
		return sa.GetBinaryExpressionType(e, st)
	case *ast.CaseExpression:
		return sa.GetCaseExpressionType(e, st)
	case *ast.IsVoidExpression:
		return "Bool"
	case *ast.DynamicDispatch:
		return sa.getDynamicDispatchType(e, st)
	case *ast.StaticDispatch:
		return sa.getStaticDispatchType(e, st)
	case *ast.ObjectIdentifier:
		// Look up the variable in the symbol table
		entry, exists := st.LookupObject(e.Value)
		if !exists {
			sa.errors = append(sa.errors, fmt.Sprintf("variable %s is not defined in the current scope", e.Value))
			return "Error" // Use a placeholder type for undefined variables
		}
		return entry.Type
    case *ast.ArrayLiteral:
        // Verify the element type exists
        elementType := e.Type.ElementType.Value
        if !sa.isTypeValid(elementType) {
            sa.errors = append(sa.errors, fmt.Sprintf("invalid element type %s for array", elementType))
            return "Error"
        }
        
        // Verify the size expression is an Int
        sizeType := sa.GetExpressionType(e.Size, st)
        if sizeType != "Int" {
            sa.errors = append(sa.errors, fmt.Sprintf("array size must be an Int, got %s", sizeType))
        }
        
        return fmt.Sprintf("Array[%s]", elementType)
        
    case *ast.ArrayAccess:
        // Verify the array expression is an array type
        arrayType := sa.GetExpressionType(e.Array, st)
        if !sa.isArrayType(arrayType) {
            sa.errors = append(sa.errors, fmt.Sprintf("cannot index non-array type %s", arrayType))
            return "Object"
        }
        
        // Verify the index expression is an Int
        indexType := sa.GetExpressionType(e.Index, st)
        if indexType != "Int" {
            sa.errors = append(sa.errors, fmt.Sprintf("array index must be an Int, got %s", indexType))
        }
        
        // Return the element type of the array
        return sa.getArrayElementType(arrayType)
    

	default:
        sa.errors = append(sa.errors, fmt.Sprintf("Unknown expression type"))
		return "Error"
	}
}

func (sa *SemanticAnalyser) GetDynamicDispatchType(dd *ast.DynamicDispatch, st *SymbolTable) string {
	return sa.getDynamicDispatchType(dd, st)
}

// Added handlers for new expression types
func (sa *SemanticAnalyser) getStaticDispatchType(sd *ast.StaticDispatch, st *SymbolTable) string {
	// Check that the static type exists.
	staticType := sd.Type.Value
	_, ok := sa.globalSymbolTable.LookupObject(staticType)
	if !ok {
		sa.errors = append(sa.errors, fmt.Sprintf("undefined type %s in static dispatch", staticType))
		return "Error"
	}

	// Compute the type of the receiver expression.
	receiverType := sa.GetExpressionType(sd.Receiver, st)

	// Ensure the receiver's type conforms to the declared static type.
	if !sa.isTypeConformant(receiverType, staticType) {
		sa.errors = append(sa.errors, fmt.Sprintf("receiver type %s does not conform to static dispatch type %s", receiverType, staticType))
	}

	// Delegate the rest of the checks to the dynamic dispatch logic.
	// Create a dummy DynamicDispatch object with the static type as the receiver's type.
	dd := &ast.DynamicDispatch{
		Receiver:  sd.Receiver,
		Method:    sd.Method,
		Arguments: sd.Arguments,
	}

	// Use the dynamic dispatch logic with the static type as the receiver's type.
	return sa.getDynamicDispatchType(dd, st)
}

func (sa *SemanticAnalyser) getDynamicDispatchType(dd *ast.DynamicDispatch, st *SymbolTable) string {
	var receiverType string
	var argType string

	// Handle the self-reference explicitly.
	if ident, ok := dd.Receiver.(*ast.ObjectIdentifier); ok && ident.Value == "self" {
		entry, exists := st.LookupObject("self")
		if !exists {
			sa.errors = append(sa.errors, "self reference not found in current scope")
			return "Error"
		}
		receiverType = entry.Type
	} else {
		// Compute the type of the receiver expression.
		receiverType = sa.GetExpressionType(dd.Receiver, st)
	}

	// Resolve SELF_TYPE to the actual class type.
	if receiverType == "SELF_TYPE" {
		receiverType = st.currentClass
	}

	// Look up the receiver type in the global symbol table.
	classEntry, ok := sa.globalSymbolTable.LookupObject(receiverType)
	if !ok {
		sa.errors = append(sa.errors, fmt.Sprintf("undefined type %s in dynamic dispatch", receiverType))
		return "Error"
	}

	// Look up the method in the class hierarchy using the unified method lookup.
	methodEntry, exists := sa.globalSymbolTable.LookupMethod(receiverType, dd.Method.Value)
	if !exists || methodEntry.Signature == nil {
		// Optionally print the symbol table for debugging.
		PrintSymbolTable(classEntry.Scope, "")
		sa.errors = append(sa.errors, fmt.Sprintf("undefined method %s in type %s", dd.Method.Value, receiverType))
		return "Error"
	}

	// Check argument conformance.
	if len(dd.Arguments) != len(methodEntry.Signature.Formals) {
		sa.errors = append(sa.errors, fmt.Sprintf("method %s expects %d arguments, got %d",
			dd.Method.Value, len(methodEntry.Signature.Formals), len(dd.Arguments)))
	} else {
		for i, arg := range dd.Arguments {
			// Check if the argument is a variable and validate its scope.
			if ident, ok := arg.(*ast.ObjectIdentifier); ok {
				varEntry, varExists := st.LookupObject(ident.Value)
				if !varExists {
					sa.errors = append(sa.errors, fmt.Sprintf("variable %s is not defined in the current scope", ident.Value))
					continue
				}
				argType = varEntry.Type
			} else {
				argType = sa.GetExpressionType(arg, st)
			}

			// Resolve SELF_TYPE in formal parameters.
			expectedType := methodEntry.Signature.Formals[i].Type.Value
			if expectedType == "SELF_TYPE" {
				expectedType = receiverType
			}

			if !sa.isTypeConformant(argType, expectedType) {
				sa.errors = append(sa.errors, fmt.Sprintf("argument %d type %s does not conform to expected type %s",
					i+1, argType, expectedType))
			}
		}
	}

	// Determine the dispatch's result type.
	declaredReturnType := methodEntry.Signature.Return.Value
	if declaredReturnType == "SELF_TYPE" {
		return receiverType
	}
	return declaredReturnType
}

// Updated existing handlers
func (sa *SemanticAnalyser) getWhileExpressionType(wexpr *ast.WhileExpression, st *SymbolTable) string {
	conditionType := sa.GetExpressionType(wexpr.Condition, st)
	if conditionType != "Bool" {
		sa.errors = append(sa.errors, fmt.Sprintf("while condition must be Bool, got %s", conditionType))
	}
	sa.GetExpressionType(wexpr.Body, st)
	return "Object" // While loops always return Object in COOL
}

func (sa *SemanticAnalyser) getBlockExpressionType(bexpr *ast.Block, st *SymbolTable) string {
	lastType := "Object"
	for _, expr := range bexpr.Expressions {
		lastType = sa.GetExpressionType(expr, st)
	}
	return lastType
}

func (sa *SemanticAnalyser) GetAssignmentExpressionType(a *ast.AssignExpr, st *SymbolTable) string {
    // Handle different types of assignment targets
    if a.Name != nil {
        // Case 1: Simple variable assignment
        
        // Look up the variable in the object environment
        entry, ok := st.LookupObject(a.Name.Value)
        if !ok {
            sa.errors = append(sa.errors, fmt.Sprintf("undefined variable %s in assignment", a.Name.Value))
            return "Error" // Default fallback type
        }

        // Get the type of the assigned expression
        exprType := sa.GetExpressionType(a.Value, st)

        // Check if the assigned type conforms to the variable's declared type
        if !sa.isTypeConformant(exprType, entry.Type) {
            sa.errors = append(sa.errors, fmt.Sprintf("cannot assign %s to variable %s of type %s", exprType, a.Name.Value, entry.Type))
        }

        return exprType
    } else if a.LeftExpr != nil {
        // Case 2: Array element assignment
        
        // Check if the left expression is an array access
        arrayAccess, ok := a.LeftExpr.(*ast.ArrayAccess)
        if !ok {
            sa.errors = append(sa.errors, "invalid array access in assignment")
            return "Error"
        }
        
        // Get the type of the array
        arrayType := sa.GetExpressionType(arrayAccess.Array, st)
        
        // Check if it's actually an array type
        if !strings.HasPrefix(arrayType, "Array[") {
            sa.errors = append(sa.errors, fmt.Sprintf("cannot index non-array type: %s", arrayType))
            return "Error"
        }
        
        // Check if the index is an Int
        indexType := sa.GetExpressionType(arrayAccess.Index, st)
        if indexType != "Int" {
            sa.errors = append(sa.errors, fmt.Sprintf("array index must be an Int, got: %s", indexType))
        }
        
        // Get the element type from the array type
        elementType := sa.getArrayElementType(arrayType)
        
        // Get the type of the value being assigned
        valueType := sa.GetExpressionType(a.Value, st)
        
        // Check if the value type conforms to the array element type
        if !sa.isTypeConformant(valueType, elementType) {
            sa.errors = append(sa.errors, fmt.Sprintf("cannot assign value of type %s to array element of type %s", valueType, elementType))
        }
        
        return elementType
    } else {
        // Case 3: Invalid assignment (neither variable nor array element)
        sa.errors = append(sa.errors, "invalid assignment: missing target")
        return "Error"
    }
}

func (sa *SemanticAnalyser) GetBinaryExpressionType(be *ast.InfixExpression, st *SymbolTable) string {
	leftType := sa.GetExpressionType(be.Left, st)
	rightType := sa.GetExpressionType(be.Right, st)

	switch be.Operator {
	case "+", "-", "*", "/":
		if leftType != "Int" || rightType != "Int" {
			sa.errors = append(sa.errors, fmt.Sprintf("operator %s applied to non-Int types %s and %s", be.Operator, leftType, rightType))
		}
		return "Int"
	case "<", "<=", "=", "|", "&":
		if leftType != rightType {
			sa.errors = append(sa.errors, fmt.Sprintf("comparison between %s and %s", leftType, rightType))
		}
		return "Bool"
	default:
		sa.errors = append(sa.errors, fmt.Sprintf("unknown operator %s", be.Operator))
		return "Error"
	}
}

func (sa *SemanticAnalyser) getIfExpressionType(ifexpr *ast.IfExpression, st *SymbolTable) string {
	conditionType := sa.GetExpressionType(ifexpr.Condition, st)
	if conditionType != "Bool" {
		sa.errors = append(sa.errors, fmt.Sprintf("condition of if statement is of type %s, expected Bool", conditionType))
		return "Error"
	}

	constype := sa.GetExpressionType(ifexpr.Consequence, st)
	alttype := sa.GetExpressionType(ifexpr.Alternative, st)

	if constype != alttype {
		sa.errors = append(sa.errors, fmt.Sprintf("ambiguous if statement return type %s vs %s", constype, alttype))
		return "Error"
	}

	return constype
}


func (sa *SemanticAnalyser) installBasicClasses() {
	// Helper to create full class AST nodes with methods
	createBaseClass := func(name, parent string, methods []*ast.Method) *ast.Class {
		features := make([]ast.Feature, len(methods))
		for i, m := range methods {
			features[i] = m
		}
		return &ast.Class{
			Token:    lexer.Token{Type: lexer.CLASS, Literal: "class"},
			Name:     &ast.TypeIdentifier{Value: name},
			Parent:   &ast.TypeIdentifier{Value: parent},
			Features: features,
		}
	}

    // Helper to create attributes for primitive types
    addPrimitiveAttribute := func(class *ast.Class, name, typeName string) {
        attr := &ast.Attribute{
            Name: newObjectIdentifier(name),
            Type: newTypeIdentifier(typeName),
            Init: nil,
        }
        class.Features = append(class.Features, attr)
    }

    // Create base classes with implicit attributes
    intClass := createBaseClass("Int", "Object", nil)
    addPrimitiveAttribute(intClass, "value", "_i32")

    boolClass := createBaseClass("Bool", "Object", nil)
    addPrimitiveAttribute(boolClass, "value", "_i1")

    stringClass := createBaseClass("String", "Object", nil)
    addPrimitiveAttribute(stringClass, "value", "_str")

    // Create IO and Object without value attributes
    objectClass := createBaseClass("Object", "", nil)

	ioClass := createBaseClass("IO", "Object", []*ast.Method{
		{
			Name:     newObjectIdentifier("out_string"),
			Formals:  []*ast.Formal{{Name: newObjectIdentifier("x"), Type: newTypeIdentifier("String")}},
			Return:   newTypeIdentifier("SELF_TYPE"),
			BodyExpr: &ast.ObjectIdentifier{Value: "self"},
		},
		{
			Name:     newObjectIdentifier("out_int"),
			Formals:  []*ast.Formal{{Name: newObjectIdentifier("x"), Type: newTypeIdentifier("Int")}},
			Return:   newTypeIdentifier("SELF_TYPE"),
			BodyExpr: &ast.ObjectIdentifier{Value: "self"},
		},
		// {
		// 	Name:    newObjectIdentifier("in_string"),
		// 	Return:   newTypeIdentifier("String"),
		// 	BodyExpr: &ast.StringLiteral{Value: ""},
		// },
		// {
		// 	Name:    newObjectIdentifier("in_int"),
		// 	Return:   newTypeIdentifier("Int"),
		// 	BodyExpr: &ast.IntegerLiteral{Value: 0},
		// },
	})

	//     {
	//         Name:     newObjectIdentifier("length"),
	//         Return:   newTypeIdentifier("Int"),
	//         BodyExpr: &ast.IntegerLiteral{Value: 0},
	//     },

	// 	{
	//         Name:     newObjectIdentifier("concat"),
	// 		Formals: []*ast.Formal{{Name: newObjectIdentifier("s"), Type: newTypeIdentifier("String")}},

	//         Return:   newTypeIdentifier("String"),
	//         BodyExpr: &ast.StringLiteral{Value: ""},
	//     },
	// })
	// 	{
	//         Name:     newObjectIdentifier("substr"),
	// 		Formals: []*ast.Formal{{Name: newObjectIdentifier("i"), Type: newTypeIdentifier("Int")},
	// 		{Name: newObjectIdentifier("l"), Type: newTypeIdentifier("Int")},
	// 	},

	//         Return:   newTypeIdentifier("String"),
	//         BodyExpr: &ast.StringLiteral{Value: ""},
	//     },

	// })

	// Register all base classes
	sa.addBaseClass(objectClass, "void") // Object default
	sa.addBaseClass(ioClass, "void")     // IO default
	sa.addBaseClass(intClass, "0")       // Int default
	sa.addBaseClass(stringClass, `""`)   // String default
	sa.addBaseClass(boolClass, "false")  // Bool default

	// Special case for primitive method bodies
	// sa.addPrimitiveMethodImplementations()
}

func (sa *SemanticAnalyser) addBaseClass(class *ast.Class, defaultValue string) {
	// Determine the parent's name; default is "Object".
	parentName := "Object"
	if class.Parent != nil && class.Parent.Value != "" {
		parentName = class.Parent.Value
	}

	// Look up the parent's scope.
	var parentScope *SymbolTable
	if parentEntry, exists := sa.globalSymbolTable.LookupObject(parentName); exists && parentEntry.Scope != nil {
		parentScope = parentEntry.Scope
	} else {
		parentScope = sa.globalSymbolTable
	}

	entry := &ObjectEntry{
		Type:   "Class",
		Parent: parentName,
		Value:  defaultValue,
		Class:  class,
		Scope:  NewSymbolTable(parentScope, class.Name.Value),
	}

	// Add methods from the AST.
	for _, feature := range class.Features {
        switch f := feature.(type) {
        case *ast.Method:
            // Existing method handling
            entry.Scope.AddMethod(f.Name.Value, f)
            
        case *ast.Attribute:
            // Add to object environment like user-defined attributes
            if _, exists := entry.Scope.LookupObject(f.Name.Value); exists {
                sa.errors = append(sa.errors, fmt.Sprintf("attribute %s redefined in class %s", 
                    f.Name.Value, class.Name.Value))
                continue
            }
            
            // Add as object entry with proper type
            entry.Scope.AddObject(f.Name.Value, f.Type.Value)
        }
    }

	// Register the class entry.
	sa.globalSymbolTable.objectEnv[class.Name.Value] = entry
}

func (sa *SemanticAnalyser) buildClassesSymboltables(program *ast.Program) {
	// Step 1: Initialize the global symbol table with built-in classes.
	sa.installBasicClasses()

	// Step 2: Process user-defined classes.
	for _, cls := range program.Classes {
		// Determine the parent's name. Default to "Object" if none specified.
		parentClassName := "Object"
		if cls.Parent != nil && cls.Parent.Value != "" {
			parentClassName = cls.Parent.Value
		}

		// Look up the parent's symbol table.
		var parentScope *SymbolTable
		if parentEntry, exists := sa.globalSymbolTable.LookupObject(parentClassName); exists && parentEntry.Scope != nil {
			parentScope = parentEntry.Scope
		} else {
			// Fallback to the global symbol table if parent's table not found.
			parentScope = sa.globalSymbolTable
		}

		// Create a new symbol table for the class, using the parent's scope.
		classScope := NewSymbolTable(parentScope, cls.Name.Value)

		// Add the "self" binding.
		classScope.AddObject("self", cls.Name.Value)

		// Process each feature in the class.
		for _, feature := range cls.Features {
			switch f := feature.(type) {
			case *ast.Attribute:
				// Avoid duplicate definitions.
				if _, exists := classScope.LookupObject(f.Name.Value); exists {
					sa.errors = append(sa.errors, fmt.Sprintf("attribute %s is already defined in class %s", f.Name.Value, cls.Name.Value))
					continue
				}
				classScope.AddObject(f.Name.Value, f.Type.Value)
			case *ast.Method:
				classScope.AddMethod(f.Name.Value, f)
			}
		}

		// Register this class in the global symbol table.
		sa.globalSymbolTable.AddClass(cls.Name.Value, parentClassName, classScope, cls)
	}
}

func (sa *SemanticAnalyser) GetNewExpressionType(ne *ast.NewExpression, st *SymbolTable) string {
	// Handle SELF_TYPE
	if ne.Type.Value == "SELF_TYPE" {
		// SELF_TYPE resolves to the current class in the symbol table
		return st.currentClass
	}

	// Look up the type in the global symbol table
	if _, ok := sa.globalSymbolTable.LookupObject(ne.Type.Value); !ok {
		sa.errors = append(sa.errors, fmt.Sprintf("undefined type %s in new expression", ne.Type.Value))
		return "Error" // Default fallback type
	}

	// Return the type value
	return ne.Type.Value
}

func (sa *SemanticAnalyser) GetLetExpressionType(le *ast.LetExpression, st *SymbolTable) string {
	// Create a new scope for the let expression.
	letScope := NewSymbolTable(st, st.currentClass)

	// Process each binding in order.
	for _, binding := range le.Bindings {
		// Compute the effective declared type:
		// if declared type is SELF_TYPE, use the current class type; otherwise, use the declared type.
		declaredType := binding.Type.GetValue()
		effectiveType := declaredType
		if declaredType == "SELF_TYPE" {
			// Assume st.CurrentClass holds the current class's name.
			effectiveType = st.currentClass
		}

		// If there is an initializer, type-check it in the *current* scope (without x defined).
		if binding.Init != nil {
			initType := sa.GetExpressionType(binding.Init, st)
			if !sa.isTypeConformant(initType, effectiveType) {
				sa.errors = append(sa.errors, fmt.Sprintf("Initializer type %s does not conform to declared type %s for variable %s", initType, effectiveType, binding.Name.Value))
			}
		}
		// Extend the letScope with the new binding.
		letScope.AddObject(binding.Name.Value, effectiveType)

		// Update st to the extended scope for subsequent bindings (if you implement multiple let as nested scopes).
		st = letScope
	}

	// Type-check the body ("in" expression) in the extended environment.
	return sa.GetExpressionType(le.In, st)
}

func (sa *SemanticAnalyser) GetUnaryExpressionType(uexpr *ast.UnaryExpression, st *SymbolTable) string {
	rightType := sa.GetExpressionType(uexpr.Expr, st)
	switch uexpr.Operator {
	case "~":
		if rightType != "Int" {
			sa.errors = append(sa.errors, fmt.Sprintf("bitwise negation on non-Int type: %s", rightType))
		}
		return "Int"
	case "not":
		if rightType != "Bool" {
			sa.errors = append(sa.errors, fmt.Sprintf("logical negation on non-Bool type: %s", rightType))
		}
		return "Bool"
	default:
		sa.errors = append(sa.errors, fmt.Sprintf("unknown unary operator %s", uexpr.Operator))
		return "Error"
	}
}

func (sa *SemanticAnalyser) GetCaseExpressionType(ce *ast.CaseExpression, st *SymbolTable) string {
	// Step 1: Get the type of the case expression's condition
	_ = sa.GetExpressionType(ce.Expr, st)

	// Step 2: Collect the types of all branches and ensure distinct types
	var branchTypes []string
	seenTypes := make(map[string]bool) // Track seen types to enforce distinctness

	for _, branch := range ce.Cases {
		// Create a new scope for the branch
		branchScope := NewSymbolTable(st, st.currentClass)
		branchScope.AddObject(branch.Name.Value, branch.Type.Value)

		// Ensure that the branch type is distinct
		if seenTypes[branch.Type.Value] {
			sa.errors = append(sa.errors, fmt.Sprintf("duplicate branch type %s in case expression", branch.Type.Value))
		} else {
			seenTypes[branch.Type.Value] = true
		}

		// Get the type of the branch's body
		branchType := sa.GetExpressionType(branch.Expr, branchScope)
		branchTypes = append(branchTypes, branchType)
	}

	// Step 3: Compute the Least Common Ancestor (LCA) of all branch types
	return sa.computeLCA(branchTypes)
}
func (sa *SemanticAnalyser) computeLCA(types []string) string {
	if len(types) == 0 {
		return "Error" // Default fallback if no types are provided
	}

	// Start with the first type as the candidate LCA
	lca := types[0]

	// Iterate through the remaining types and find the common ancestor
	for _, typ := range types[1:] {
		lca = sa.findCommonAncestor(lca, typ)
		if lca == "Object" {
			break // No need to continue if the LCA is already Object
		}
	}

	return lca
}

func (sa *SemanticAnalyser) findCommonAncestor(type1, type2 string) string {
	// Walk up the inheritance hierarchy for type1
	ancestors1 := sa.getAncestors(type1)

	// Walk up the inheritance hierarchy for type2
	ancestors2 := sa.getAncestors(type2)

	// Find the first common ancestor
	for _, ancestor := range ancestors1 {
		for _, other := range ancestors2 {
			if ancestor == other {
				return ancestor
			}
		}
	}

	// If no common ancestor is found, return Object
	return "Object"
}

func (sa *SemanticAnalyser) getAncestors(typ string) []string {
	ancestors := []string{}
	current := typ

	// Traverse the inheritance hierarchy until reaching Object
	for current != "" && current != "Object" {
		ancestors = append(ancestors, current)
		parent, exists := sa.classHierarchy[current]
		if !exists || parent == current { // Prevent infinite loops
			break
		}
		current = parent
	}

	// Add Object as the root ancestor
	ancestors = append(ancestors, "Object")
	return ancestors
}

func (sa *SemanticAnalyser) isArrayType(typeName string) bool {
    return strings.HasPrefix(typeName, "Array[") && strings.HasSuffix(typeName, "]")
}




// Extract the element type from an array type
func (sa *SemanticAnalyser) getArrayElementType(arrayType string) string {
    if !sa.isArrayType(arrayType) {
        return ""
    }
    
    // Extract element type from "Array[ElementType]"
    return arrayType[6 : len(arrayType)-1]
}

// Check if a type or parametrized type is valid
func (sa *SemanticAnalyser) isTypeValid(typeName string) bool {
    // Check if it's an array type
    if strings.HasPrefix(typeName, "Array[") && strings.HasSuffix(typeName, "]") {
        // Extract the element type
        elementType := typeName[6 : len(typeName)-1]
        // Check if the element type is valid
        return sa.isTypeValid(elementType)
    }
    
    // Basic COOL types
    if typeName == "Int" || typeName == "String" || typeName == "Bool" ||  typeName == "IO"  {
        return true
    }
    
    // Check if it's a user-defined class
    // for _, class := range sa.classes {
    //     if class.Name.Value == typeName {
    //         return true
    //     }
    // }
    
    return false
}