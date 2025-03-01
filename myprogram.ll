%Class.Int = type { i8*, i32 }
%Class.String = type { i8*, i8* }
%Class.Bool = type { i8*, i1 }
%Class.B = type { i8* }
%Class.Main = type { i8*, %Class.IO* }
%Class.Object = type { i8* }
%Class.IO = type { i8* }

@.str.printf = global [3 x i8] c"%s\0A"
@.str.printf_int = global [3 x i8] c"%d\0A"
@case_abort_msg = global [26 x i8] c"ERROR: Case match failed!\0A"
@vtable_String = global [0 x i8*] []
@vtable_IO = global [2 x i8*] [i8* bitcast (%Class.IO* (%Class.IO*, %Class.Int*)* @IO.out_int to i8*), i8* bitcast (%Class.IO* (%Class.IO*, %Class.String*)* @IO.out_string to i8*)]
@vtable_Object = global [0 x i8*] []
@vtable_Int = global [0 x i8*] []
@vtable_Bool = global [0 x i8*] []
@vtable_B = constant [1 x i8*] [i8* bitcast (%Class.String* (%Class.B*)* @B.method_string to i8*)]
@vtable_Main = constant [2 x i8*] [i8* bitcast (%Class.String* (%Class.Main*)* @Main.method_string to i8*), i8* bitcast (%Class.Int* (%Class.Main*)* @Main.main to i8*)]
@.str.10 = global [4 x i8] c"sami"
@.str.11 = global [9 x i8] c"not hello"

declare i32 @printf(i8* %format, ...)

define %Class.IO* @IO.out_string(%Class.IO* %self, %Class.String* %x) {
entry:
	%0 = bitcast [3 x i8]* @.str.printf to i8*
	%1 = getelementptr %Class.String, %Class.String* %x, i32 0, i32 1
	%2 = load i8*, i8** %1
	%3 = call i32 (i8*, ...) @printf(i8* %0, i8* %2)
	ret %Class.IO* %self
}

define %Class.IO* @IO.out_int(%Class.IO* %self, %Class.Int* %x) {
entry:
	%0 = bitcast [3 x i8]* @.str.printf_int to i8*
	%1 = getelementptr %Class.Int, %Class.Int* %x, i32 0, i32 1
	%2 = load i32, i32* %1
	%3 = call i32 (i8*, ...) @printf(i8* %0, i32 %2)
	ret %Class.IO* %self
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
	%1 = bitcast [0 x i8*]* @vtable_Object to i8*
	store i8* %1, i8** %0
	ret %Class.Object* %self
}

define %Class.Int* @Int.init(%Class.Int* %self) {
entry:
	%0 = getelementptr %Class.Int, %Class.Int* %self, i32 0, i32 0
	%1 = bitcast [0 x i8*]* @vtable_Int to i8*
	store i8* %1, i8** %0
	%2 = getelementptr %Class.Int, %Class.Int* %self, i32 0, i32 1
	store i32 0, i32* %2
	ret %Class.Int* %self
}

define %Class.Bool* @Bool.init(%Class.Bool* %self) {
entry:
	%0 = getelementptr %Class.Bool, %Class.Bool* %self, i32 0, i32 0
	%1 = bitcast [0 x i8*]* @vtable_Bool to i8*
	store i8* %1, i8** %0
	%2 = getelementptr %Class.Bool, %Class.Bool* %self, i32 0, i32 1
	store i1 false, i1* %2
	ret %Class.Bool* %self
}

define %Class.String* @String.init(%Class.String* %self) {
entry:
	%0 = getelementptr %Class.String, %Class.String* %self, i32 0, i32 0
	%1 = bitcast [0 x i8*]* @vtable_String to i8*
	store i8* %1, i8** %0
	%2 = getelementptr %Class.String, %Class.String* %self, i32 0, i32 1
	store i8* null, i8** %2
	ret %Class.String* %self
}

define %Class.IO* @IO.init(%Class.IO* %self) {
entry:
	%0 = getelementptr %Class.IO, %Class.IO* %self, i32 0, i32 0
	%1 = bitcast [2 x i8*]* @vtable_IO to i8*
	store i8* %1, i8** %0
	ret %Class.IO* %self
}

define %Class.String* @B.method_string(%Class.B* %self) {
entry:
	%0 = call i8* @malloc(i32 16)
	%1 = bitcast i8* %0 to %Class.String*
	%2 = call %Class.String* @String.init(%Class.String* %1)
	%3 = getelementptr %Class.String, %Class.String* %1, i32 0, i32 1
	%4 = bitcast [4 x i8]* @.str.10 to i8*
	store i8* %4, i8** %3
	ret %Class.String* %1
}

define %Class.String* @Main.method_string(%Class.Main* %self) {
entry:
	%0 = getelementptr %Class.Main, %Class.Main* %self, i32 0, i32 1
	%1 = call i8* @malloc(i32 16)
	%2 = bitcast i8* %1 to %Class.String*
	%3 = call %Class.String* @String.init(%Class.String* %2)
	%4 = getelementptr %Class.String, %Class.String* %2, i32 0, i32 1
	%5 = bitcast [9 x i8]* @.str.11 to i8*
	store i8* %5, i8** %4
	ret %Class.String* %2
}

define %Class.Int* @Main.main(%Class.Main* %self) {
entry:
	%0 = getelementptr %Class.Main, %Class.Main* %self, i32 0, i32 1
	%1 = load %Class.IO*, %Class.IO** %0
	%2 = getelementptr %Class.IO, %Class.IO* %1, i32 0, i32 0
	%3 = load i8*, i8** %2
	%4 = bitcast i8* %3 to i8**
	%5 = getelementptr i8*, i8** %4, i32 1
	%6 = load i8*, i8** %5
	%7 = bitcast i8* %6 to %Class.IO* (%Class.IO*, %Class.String*)*
	%8 = getelementptr %Class.Main, %Class.Main* %self, i32 0, i32 0
	%9 = load i8*, i8** %8
	%10 = bitcast i8* %9 to i8**
	%11 = getelementptr i8*, i8** %10, i32 0
	%12 = load i8*, i8** %11
	%13 = bitcast i8* %12 to %Class.String* (%Class.Main*)*
	%14 = call %Class.String* %13(%Class.Main* %self)
	%15 = call %Class.IO* %7(%Class.IO* %1, %Class.String* %14)
	%16 = call i8* @malloc(i32 12)
	%17 = bitcast i8* %16 to %Class.Int*
	%18 = call %Class.Int* @Int.init(%Class.Int* %17)
	%19 = getelementptr %Class.Int, %Class.Int* %17, i32 0, i32 1
	store i32 0, i32* %19
	ret %Class.Int* %17
}

declare i8* @malloc(i32 %size)

define %Class.B* @B.init(%Class.B* %self) {
entry:
	%0 = getelementptr %Class.B, %Class.B* %self, i32 0, i32 0
	%1 = bitcast [1 x i8*]* @vtable_B to i8*
	store i8* %1, i8** %0
	ret %Class.B* %self
}

define %Class.Main* @Main.init(%Class.Main* %self) {
entry:
	%0 = getelementptr %Class.Main, %Class.Main* %self, i32 0, i32 0
	%1 = bitcast [2 x i8*]* @vtable_Main to i8*
	store i8* %1, i8** %0
	%2 = getelementptr %Class.Main, %Class.Main* %self, i32 0, i32 1
	%3 = call i8* @malloc(i32 8)
	%4 = bitcast i8* %3 to %Class.IO*
	%5 = call %Class.IO* @IO.init(%Class.IO* %4)
	store %Class.IO* %5, %Class.IO** %2
	ret %Class.Main* %self
}
