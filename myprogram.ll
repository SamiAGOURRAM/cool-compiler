%Class.Bool = type { i8*, i1 }
%Class.Main = type { i8*, %Class.IO*, %Class.String* }
%Class.Object = type { i8* }
%Class.IO = type { i8* }
%Class.Int = type { i8*, i32 }
%Class.String = type { i8*, i8* }

@.str.printf = global [3 x i8] c"%s\0A"
@.str.printf_int = global [3 x i8] c"%d\0A"
@case_abort_msg = global [26 x i8] c"ERROR: Case match failed!\0A"
@div_zero_msg = global [24 x i8] c"ERROR: Division by zero\0A"
@vtable_Int = global [0 x i8*] []
@vtable_Bool = global [0 x i8*] []
@vtable_String = global [0 x i8*] []
@vtable_IO = global [2 x i8*] [i8* bitcast (%Class.IO* (%Class.IO*, %Class.Int*)* @IO.out_int to i8*), i8* bitcast (%Class.IO* (%Class.IO*, %Class.String*)* @IO.out_string to i8*)]
@vtable_Object = global [0 x i8*] []
@vtable_Main = constant [1 x i8*] [i8* bitcast (%Class.Int* (%Class.Main*)* @Main.main to i8*)]
@.str.10 = global [4 x i8] c"sami"
@.str.11 = global [4 x i8] c"sami"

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

define %Class.Int* @Main.main(%Class.Main* %self) {
entry:
	%0 = getelementptr %Class.Main, %Class.Main* %self, i32 0, i32 1
	%1 = getelementptr %Class.Main, %Class.Main* %self, i32 0, i32 2
	%2 = load %Class.String*, %Class.String** %1
	%3 = call i8* @malloc(i32 16)
	%4 = bitcast i8* %3 to %Class.String*
	%5 = call %Class.String* @String.init(%Class.String* %4)
	%6 = getelementptr %Class.String, %Class.String* %4, i32 0, i32 1
	%7 = bitcast [4 x i8]* @.str.10 to i8*
	store i8* %7, i8** %6
	%8 = getelementptr %Class.String, %Class.String* %2, i32 0, i32 1
	%9 = load i8*, i8** %8
	%10 = getelementptr %Class.String, %Class.String* %4, i32 0, i32 1
	%11 = load i8*, i8** %10
	%12 = call i32 @strcmp(i8* %9, i8* %11)
	%13 = icmp eq i32 %12, 0
	%14 = call i8* @malloc(i32 8)
	%15 = bitcast i8* %14 to %Class.Bool*
	%16 = call %Class.Bool* @Bool.init(%Class.Bool* %15)
	%17 = getelementptr %Class.Bool, %Class.Bool* %15, i32 0, i32 1
	store i1 %13, i1* %17
	%18 = getelementptr %Class.Bool, %Class.Bool* %15, i32 0, i32 1
	%19 = load i1, i1* %18
	br i1 %19, label %if_then, label %if_else

if_then:
	%20 = load %Class.IO*, %Class.IO** %0
	%21 = getelementptr %Class.IO, %Class.IO* %20, i32 0, i32 0
	%22 = load i8*, i8** %21
	%23 = bitcast i8* %22 to i8**
	%24 = getelementptr i8*, i8** %23, i32 0
	%25 = load i8*, i8** %24
	%26 = bitcast i8* %25 to %Class.IO* (%Class.IO*, %Class.Int*)*
	%27 = call i8* @malloc(i32 12)
	%28 = bitcast i8* %27 to %Class.Int*
	%29 = call %Class.Int* @Int.init(%Class.Int* %28)
	%30 = getelementptr %Class.Int, %Class.Int* %28, i32 0, i32 1
	store i32 1, i32* %30
	%31 = call %Class.IO* %26(%Class.IO* %20, %Class.Int* %28)
	br label %if_merge

if_else:
	%32 = load %Class.IO*, %Class.IO** %0
	%33 = getelementptr %Class.IO, %Class.IO* %32, i32 0, i32 0
	%34 = load i8*, i8** %33
	%35 = bitcast i8* %34 to i8**
	%36 = getelementptr i8*, i8** %35, i32 0
	%37 = load i8*, i8** %36
	%38 = bitcast i8* %37 to %Class.IO* (%Class.IO*, %Class.Int*)*
	%39 = call i8* @malloc(i32 12)
	%40 = bitcast i8* %39 to %Class.Int*
	%41 = call %Class.Int* @Int.init(%Class.Int* %40)
	%42 = getelementptr %Class.Int, %Class.Int* %40, i32 0, i32 1
	store i32 0, i32* %42
	%43 = call %Class.IO* %38(%Class.IO* %32, %Class.Int* %40)
	br label %if_merge

if_merge:
	%44 = phi %Class.IO* [ %31, %if_then ], [ %43, %if_else ]
	%45 = call i8* @malloc(i32 12)
	%46 = bitcast i8* %45 to %Class.Int*
	%47 = call %Class.Int* @Int.init(%Class.Int* %46)
	%48 = getelementptr %Class.Int, %Class.Int* %46, i32 0, i32 1
	store i32 0, i32* %48
	ret %Class.Int* %46
}

declare i8* @malloc(i32 %size)

declare i32 @strcmp(i8* %s1, i8* %s2)

define %Class.Main* @Main.init(%Class.Main* %self) {
entry:
	%0 = getelementptr %Class.Main, %Class.Main* %self, i32 0, i32 0
	%1 = bitcast [1 x i8*]* @vtable_Main to i8*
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
	%11 = bitcast [4 x i8]* @.str.11 to i8*
	store i8* %11, i8** %10
	store %Class.String* %8, %Class.String** %3
	ret %Class.Main* %self
}
