%Class.String = type { i8*, i8* }
%Class.Bool = type { i8*, i1 }
%Class.Main = type { i8*, %Class.IO* }
%Class.Object = type { i8* }
%Class.IO = type { i8* }
%Class.Int = type { i8*, i32 }

@.str.printf = global [3 x i8] c"%s\0A"
@.str.printf_int = global [3 x i8] c"%d\0A"
@case_abort_msg = global [26 x i8] c"ERROR: Case match failed!\0A"
@vtable_Object = global [0 x i8*] []
@vtable_Int = global [0 x i8*] []
@vtable_Bool = global [0 x i8*] []
@vtable_String = global [0 x i8*] []
@vtable_IO = global [2 x i8*] [i8* bitcast (%Class.IO* (%Class.IO*, %Class.Int*)* @IO.out_int to i8*), i8* bitcast (%Class.IO* (%Class.IO*, %Class.String*)* @IO.out_string to i8*)]
@vtable_Main = constant [1 x i8*] [i8* bitcast (%Class.Int* (%Class.Main*)* @Main.main to i8*)]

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
	%1 = alloca %Class.Int*
	%2 = call i8* @malloc(i32 12)
	%3 = bitcast i8* %2 to %Class.Int*
	%4 = call %Class.Int* @Int.init(%Class.Int* %3)
	%5 = getelementptr %Class.Int, %Class.Int* %3, i32 0, i32 1
	store i32 5, i32* %5
	store %Class.Int* %3, %Class.Int** %1
	br label %while_cond

while_cond:
	%6 = call i8* @malloc(i32 12)
	%7 = bitcast i8* %6 to %Class.Int*
	%8 = call %Class.Int* @Int.init(%Class.Int* %7)
	%9 = getelementptr %Class.Int, %Class.Int* %7, i32 0, i32 1
	store i32 0, i32* %9
	%10 = load %Class.Int*, %Class.Int** %1
	%11 = getelementptr %Class.Int, %Class.Int* %7, i32 0, i32 1
	%12 = load i32, i32* %11
	%13 = getelementptr %Class.Int, %Class.Int* %10, i32 0, i32 1
	%14 = load i32, i32* %13
	%15 = icmp slt i32 %12, %14
	%16 = alloca %Class.Bool
	%17 = call %Class.Bool* @Bool.init(%Class.Bool* %16)
	%18 = getelementptr %Class.Bool, %Class.Bool* %16, i32 0, i32 1
	store i1 %15, i1* %18
	%19 = getelementptr %Class.Bool, %Class.Bool* %16, i32 0, i32 1
	%20 = load i1, i1* %19
	br i1 %20, label %while_body, label %while_exit

while_body:
	%21 = load %Class.Int*, %Class.Int** %1
	%22 = call i8* @malloc(i32 12)
	%23 = bitcast i8* %22 to %Class.Int*
	%24 = call %Class.Int* @Int.init(%Class.Int* %23)
	%25 = getelementptr %Class.Int, %Class.Int* %23, i32 0, i32 1
	store i32 1, i32* %25
	%26 = getelementptr %Class.Int, %Class.Int* %21, i32 0, i32 1
	%27 = load i32, i32* %26
	%28 = getelementptr %Class.Int, %Class.Int* %23, i32 0, i32 1
	%29 = load i32, i32* %28
	%30 = sub i32 %27, %29
	%31 = alloca %Class.Int
	%32 = call %Class.Int* @Int.init(%Class.Int* %31)
	%33 = getelementptr %Class.Int, %Class.Int* %31, i32 0, i32 1
	store i32 %30, i32* %33
	store %Class.Int* %31, %Class.Int** %1
	%34 = load %Class.IO*, %Class.IO** %0
	%35 = getelementptr %Class.IO, %Class.IO* %34, i32 0, i32 0
	%36 = load i8*, i8** %35
	%37 = bitcast i8* %36 to i8**
	%38 = getelementptr i8*, i8** %37, i32 0
	%39 = load i8*, i8** %38
	%40 = bitcast i8* %39 to %Class.IO* (%Class.IO*, %Class.Int*)*
	%41 = load %Class.Int*, %Class.Int** %1
	%42 = call %Class.IO* %40(%Class.IO* %34, %Class.Int* %41)
	br label %while_cond

while_exit:
	%43 = load %Class.Int*, %Class.Int** %1
	ret %Class.Int* %43
}

declare i8* @malloc(i32 %size)

define %Class.Main* @Main.init(%Class.Main* %self) {
entry:
	%0 = getelementptr %Class.Main, %Class.Main* %self, i32 0, i32 0
	%1 = bitcast [1 x i8*]* @vtable_Main to i8*
	store i8* %1, i8** %0
	%2 = getelementptr %Class.Main, %Class.Main* %self, i32 0, i32 1
	%3 = call i8* @malloc(i32 8)
	%4 = bitcast i8* %3 to %Class.IO*
	%5 = call %Class.IO* @IO.init(%Class.IO* %4)
	store %Class.IO* %5, %Class.IO** %2
	ret %Class.Main* %self
}
