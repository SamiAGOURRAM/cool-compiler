%Class.Array = type { i8*, i32, i8* }
%Class.Object = type { i8* }
%Class.IO = type { i8* }
%Class.Int = type { i8*, i32 }
%Class.String = type { i8*, i8* }
%Class.Bool = type { i8*, i1 }
%Class.Main = type { i8*, %Class.IO*, %Class.String* }

@vtable_Array = constant [1 x i8*] [i8* bitcast (void (%Class.Object*)* @Object.abort to i8*)]
@.str.printf_int = global [3 x i8] c"%d\0A"
@abort_msg = global [23 x i8] c"ERROR: Program aborted\0A"
@case_abort_msg = global [26 x i8] c"ERROR: Case match failed!\0A"
@div_zero_msg = global [24 x i8] c"ERROR: Division by zero\0A"
@vtable_String = global [3 x i8*] [i8* bitcast (void (%Class.Object*)* @Object.abort to i8*), i8* bitcast (%Class.String* (%Class.String*, %Class.String*)* @String.concat to i8*), i8* bitcast (%Class.Int* (%Class.String*)* @String.length to i8*)]
@vtable_IO = global [3 x i8*] [i8* bitcast (void (%Class.Object*)* @Object.abort to i8*), i8* bitcast (%Class.IO* (%Class.IO*, %Class.Int*)* @IO.out_int to i8*), i8* bitcast (%Class.IO* (%Class.IO*, %Class.String*)* @IO.out_string to i8*)]
@vtable_Object = global [1 x i8*] [i8* bitcast (void (%Class.Object*)* @Object.abort to i8*)]
@vtable_Int = global [1 x i8*] [i8* bitcast (void (%Class.Object*)* @Object.abort to i8*)]
@vtable_Bool = global [1 x i8*] [i8* bitcast (void (%Class.Object*)* @Object.abort to i8*)]
@vtable_Main = constant [2 x i8*] [i8* bitcast (void (%Class.Object*)* @Object.abort to i8*), i8* bitcast (%Class.Int* (%Class.Main*)* @Main.main to i8*)]
@.str.11 = global [0 x i8] c""

define %Class.Array* @Array.init(%Class.Array* %self) {
0:
	%1 = getelementptr %Class.Array, %Class.Array* %self, i32 0, i32 0
	%2 = bitcast [1 x i8*]* @vtable_Array to i8*
	store i8* %2, i8** %1
	%3 = getelementptr %Class.Array, %Class.Array* %self, i32 0, i32 1
	store i32 0, i32* %3
	%4 = getelementptr %Class.Array, %Class.Array* %self, i32 0, i32 2
	store i8* null, i8** %4
	ret %Class.Array* %self
}

declare i32 @printf(i8* %format, ...)

define %Class.IO* @IO.out_string(%Class.IO* %self, %Class.String* %x) {
entry:
	%0 = getelementptr %Class.String, %Class.String* %x, i32 0, i32 1
	%1 = load i8*, i8** %0
	%2 = call i32 @puts(i8* %1)
	ret %Class.IO* %self
}

declare i32 @puts(i8* %str)

define %Class.IO* @IO.out_int(%Class.IO* %self, %Class.Int* %x) {
entry:
	%0 = bitcast [3 x i8]* @.str.printf_int to i8*
	%1 = getelementptr %Class.Int, %Class.Int* %x, i32 0, i32 1
	%2 = load i32, i32* %1
	%3 = call i32 (i8*, ...) @printf(i8* %0, i32 %2)
	ret %Class.IO* %self
}

define %Class.Int* @String.length(%Class.String* %self) {
entry:
	%0 = getelementptr %Class.String, %Class.String* %self, i32 0, i32 1
	%1 = load i8*, i8** %0
	%2 = call i32 @strlen(i8* %1)
	%3 = call i8* @malloc(i32 12)
	%4 = bitcast i8* %3 to %Class.Int*
	%5 = getelementptr %Class.Int, %Class.Int* %4, i32 0, i32 1
	store i32 %2, i32* %5
	ret %Class.Int* %4
}

declare i32 @strlen(i8* %str)

declare i8* @malloc(i32 %size)

define %Class.String* @String.concat(%Class.String* %self, %Class.String* %s) {
entry:
	%0 = getelementptr %Class.String, %Class.String* %self, i32 0, i32 1
	%1 = load i8*, i8** %0
	%2 = getelementptr %Class.String, %Class.String* %s, i32 0, i32 1
	%3 = load i8*, i8** %2
	%4 = call i32 @strlen(i8* %1)
	%5 = call i32 @strlen(i8* %3)
	%6 = add i32 %4, %5
	%7 = add i32 %6, 1
	%8 = call i8* @malloc(i32 %7)
	%9 = call i8* @strcpy(i8* %8, i8* %1)
	%10 = call i8* @strcat(i8* %8, i8* %3)
	%11 = call i8* @malloc(i32 16)
	%12 = bitcast i8* %11 to %Class.String*
	%13 = getelementptr %Class.String, %Class.String* %12, i32 0, i32 1
	store i8* %8, i8** %13
	ret %Class.String* %12
}

declare i8* @strcpy(i8* %dest, i8* %src)

declare i8* @strcat(i8* %dest, i8* %src)

define void @Object.abort(%Class.Object* %self) {
entry:
	%0 = bitcast [23 x i8]* @abort_msg to i8*
	%1 = call i32 (i8*, ...) @printf(i8* %0)
	call void @exit(i32 1)
	unreachable
}

declare void @exit(i32 %code)

define i1 @instance_of(i8* %obj, i8* %vtable) {
entry:
	%0 = bitcast i8* %obj to i8**
	%1 = load i8*, i8** %0
	%2 = icmp eq i8* %1, %vtable
	ret i1 %2
}

define void @abort_case() {
entry:
	%0 = bitcast [26 x i8]* @case_abort_msg to i8*
	%1 = call i32 (i8*, ...) @printf(i8* %0)
	call void @exit(i32 1)
	ret void
}

define %Class.Int* @main() {
entry:
	%0 = alloca %Class.Main
	%1 = call %Class.Main* @Main.init(%Class.Main* %0)
	%2 = call %Class.Int* @Main.main(%Class.Main* %0)
	ret %Class.Int* %2
}

define %Class.Object* @Object.init(%Class.Object* %self) {
entry:
	%0 = getelementptr %Class.Object, %Class.Object* %self, i32 0, i32 0
	%1 = bitcast [1 x i8*]* @vtable_Object to i8*
	store i8* %1, i8** %0
	ret %Class.Object* %self
}

define %Class.Int* @Int.init(%Class.Int* %self) {
entry:
	%0 = getelementptr %Class.Int, %Class.Int* %self, i32 0, i32 0
	%1 = bitcast [1 x i8*]* @vtable_Int to i8*
	store i8* %1, i8** %0
	%2 = getelementptr %Class.Int, %Class.Int* %self, i32 0, i32 1
	store i32 0, i32* %2
	ret %Class.Int* %self
}

define %Class.Bool* @Bool.init(%Class.Bool* %self) {
entry:
	%0 = getelementptr %Class.Bool, %Class.Bool* %self, i32 0, i32 0
	%1 = bitcast [1 x i8*]* @vtable_Bool to i8*
	store i8* %1, i8** %0
	%2 = getelementptr %Class.Bool, %Class.Bool* %self, i32 0, i32 1
	store i1 false, i1* %2
	ret %Class.Bool* %self
}

define %Class.String* @String.init(%Class.String* %self) {
entry:
	%0 = getelementptr %Class.String, %Class.String* %self, i32 0, i32 0
	%1 = bitcast [3 x i8*]* @vtable_String to i8*
	store i8* %1, i8** %0
	%2 = getelementptr %Class.String, %Class.String* %self, i32 0, i32 1
	store i8* null, i8** %2
	ret %Class.String* %self
}

define %Class.IO* @IO.init(%Class.IO* %self) {
entry:
	%0 = getelementptr %Class.IO, %Class.IO* %self, i32 0, i32 0
	%1 = bitcast [3 x i8*]* @vtable_IO to i8*
	store i8* %1, i8** %0
	ret %Class.IO* %self
}

define %Class.Int* @Main.main(%Class.Main* %self) {
entry:
	%0 = getelementptr %Class.Main, %Class.Main* %self, i32 0, i32 1
	%1 = getelementptr %Class.Main, %Class.Main* %self, i32 0, i32 2
	%2 = load %Class.IO*, %Class.IO** %0
	%3 = getelementptr %Class.IO, %Class.IO* %2, i32 0, i32 0
	%4 = load i8*, i8** %3
	%5 = bitcast i8* %4 to i8**
	%6 = getelementptr i8*, i8** %5, i32 2
	%7 = load i8*, i8** %6
	%8 = bitcast i8* %7 to %Class.IO* (%Class.IO*, %Class.String*)*
	%9 = load %Class.String*, %Class.String** %1
	%10 = call %Class.IO* %8(%Class.IO* %2, %Class.String* %9)
	%11 = call i8* @malloc(i32 12)
	%12 = bitcast i8* %11 to %Class.Int*
	%13 = call %Class.Int* @Int.init(%Class.Int* %12)
	%14 = getelementptr %Class.Int, %Class.Int* %12, i32 0, i32 1
	store i32 0, i32* %14
	ret %Class.Int* %12
}

define %Class.Main* @Main.init(%Class.Main* %self) {
entry:
	%0 = getelementptr %Class.Main, %Class.Main* %self, i32 0, i32 0
	%1 = bitcast [2 x i8*]* @vtable_Main to i8*
	store i8* %1, i8** %0
	%2 = getelementptr %Class.Main, %Class.Main* %self, i32 0, i32 1
	%3 = getelementptr %Class.Main, %Class.Main* %self, i32 0, i32 2
	%4 = call i8* @malloc(i32 8)
	%5 = bitcast i8* %4 to %Class.IO*
	%6 = call %Class.IO* @IO.init(%Class.IO* %5)
	store %Class.IO* %6, %Class.IO** %2
	%7 = call i8* @malloc(i32 16)
	%8 = bitcast i8* %7 to %Class.String*
	%9 = call %Class.String* @String.init(%Class.String* %8)
	%10 = getelementptr %Class.String, %Class.String* %8, i32 0, i32 1
	%11 = bitcast [0 x i8]* @.str.11 to i8*
	store i8* %11, i8** %10
	store %Class.String* %8, %Class.String** %3
	ret %Class.Main* %self
}
