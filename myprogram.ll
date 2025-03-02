%Class.Array = type { i8*, i32, i8* }
%Class.Object = type { i8* }
%Class.IO = type { i8* }
%Class.Int = type { i8*, i32 }
%Class.String = type { i8*, i8* }
%Class.Bool = type { i8*, i1 }
%Class.Main = type { i8*, %Class.IO*, %Class.Array* }

@vtable_Array = constant [0 x i8*] []
@.str.printf = global [3 x i8] c"%s\0A"
@.str.printf_int = global [3 x i8] c"%d\0A"
@case_abort_msg = global [26 x i8] c"ERROR: Case match failed!\0A"
@div_zero_msg = global [24 x i8] c"ERROR: Division by zero\0A"
@vtable_String = global [0 x i8*] []
@vtable_IO = global [2 x i8*] [i8* bitcast (%Class.IO* (%Class.IO*, %Class.Int*)* @IO.out_int to i8*), i8* bitcast (%Class.IO* (%Class.IO*, %Class.String*)* @IO.out_string to i8*)]
@vtable_Object = global [0 x i8*] []
@vtable_Int = global [0 x i8*] []
@vtable_Bool = global [0 x i8*] []
@vtable_Main = constant [1 x i8*] [i8* bitcast (%Class.Int* (%Class.Main*)* @Main.main to i8*)]
@array_bounds_error = global [33 x i8] c"ERROR: Array index out of bounds\0A"

define %Class.Array* @Array.init(%Class.Array* %self) {
0:
	%1 = getelementptr %Class.Array, %Class.Array* %self, i32 0, i32 0
	%2 = bitcast [0 x i8*]* @vtable_Array to i8*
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
	%2 = load %Class.Array*, %Class.Array** %1
	%3 = call i8* @malloc(i32 12)
	%4 = bitcast i8* %3 to %Class.Int*
	%5 = call %Class.Int* @Int.init(%Class.Int* %4)
	%6 = getelementptr %Class.Int, %Class.Int* %4, i32 0, i32 1
	store i32 0, i32* %6
	%7 = getelementptr %Class.Int, %Class.Int* %4, i32 0, i32 1
	%8 = load i32, i32* %7
	%9 = call i8* @malloc(i32 12)
	%10 = bitcast i8* %9 to %Class.Int*
	%11 = call %Class.Int* @Int.init(%Class.Int* %10)
	%12 = getelementptr %Class.Int, %Class.Int* %10, i32 0, i32 1
	store i32 1, i32* %12
	%13 = getelementptr %Class.Array, %Class.Array* %2, i32 0, i32 1
	%14 = load i32, i32* %13
	%15 = icmp slt i32 %8, 0
	%16 = icmp sge i32 %8, %14
	%17 = or i1 %15, %16
	br i1 %17, label %array_assign_error_0x14b40f0, label %array_assign_ok_0x14b40f0

array_assign_ok_0x14b40f0:
	%18 = getelementptr %Class.Array, %Class.Array* %2, i32 0, i32 2
	%19 = load i8*, i8** %18
	%20 = bitcast i8* %19 to i8**
	%21 = getelementptr i8*, i8** %20, i32 %8
	%22 = bitcast %Class.Int* %10 to i8*
	store i8* %22, i8** %21
	%23 = load %Class.Array*, %Class.Array** %1
	%24 = call i8* @malloc(i32 12)
	%25 = bitcast i8* %24 to %Class.Int*
	%26 = call %Class.Int* @Int.init(%Class.Int* %25)
	%27 = getelementptr %Class.Int, %Class.Int* %25, i32 0, i32 1
	store i32 1, i32* %27
	%28 = getelementptr %Class.Int, %Class.Int* %25, i32 0, i32 1
	%29 = load i32, i32* %28
	%30 = load %Class.Array*, %Class.Array** %1
	%31 = call i8* @malloc(i32 12)
	%32 = bitcast i8* %31 to %Class.Int*
	%33 = call %Class.Int* @Int.init(%Class.Int* %32)
	%34 = getelementptr %Class.Int, %Class.Int* %32, i32 0, i32 1
	store i32 0, i32* %34
	%35 = getelementptr %Class.Int, %Class.Int* %32, i32 0, i32 1
	%36 = load i32, i32* %35
	%37 = getelementptr %Class.Array, %Class.Array* %30, i32 0, i32 1
	%38 = load i32, i32* %37
	%39 = icmp slt i32 %36, 0
	%40 = icmp sge i32 %36, %38
	%41 = or i1 %39, %40
	br i1 %41, label %array_access_error_0x14b41b0, label %array_access_ok_0x14b41b0

array_assign_error_0x14b40f0:
	%42 = bitcast [33 x i8]* @array_bounds_error to i8*
	%43 = call i32 (i8*, ...) @printf(i8* %42)
	call void @exit(i32 1)
	unreachable

array_access_ok_0x14b41b0:
	%44 = getelementptr %Class.Array, %Class.Array* %30, i32 0, i32 2
	%45 = load i8*, i8** %44
	%46 = bitcast i8* %45 to i8**
	%47 = getelementptr i8*, i8** %46, i32 %36
	%48 = load i8*, i8** %47
	%49 = bitcast i8* %48 to %Class.Int*
	%50 = bitcast %Class.Int* %49 to %Class.Int*
	%51 = getelementptr %Class.Array, %Class.Array* %23, i32 0, i32 1
	%52 = load i32, i32* %51
	%53 = icmp slt i32 %29, 0
	%54 = icmp sge i32 %29, %52
	%55 = or i1 %53, %54
	br i1 %55, label %array_assign_error_0x14b4180, label %array_assign_ok_0x14b4180

array_access_error_0x14b41b0:
	%56 = bitcast [33 x i8]* @array_bounds_error to i8*
	%57 = call i32 (i8*, ...) @printf(i8* %56)
	call void @exit(i32 1)
	unreachable

array_assign_ok_0x14b4180:
	%58 = getelementptr %Class.Array, %Class.Array* %23, i32 0, i32 2
	%59 = load i8*, i8** %58
	%60 = bitcast i8* %59 to i8**
	%61 = getelementptr i8*, i8** %60, i32 %29
	%62 = bitcast %Class.Int* %50 to i8*
	store i8* %62, i8** %61
	%63 = load %Class.IO*, %Class.IO** %0
	%64 = getelementptr %Class.IO, %Class.IO* %63, i32 0, i32 0
	%65 = load i8*, i8** %64
	%66 = bitcast i8* %65 to i8**
	%67 = getelementptr i8*, i8** %66, i32 0
	%68 = load i8*, i8** %67
	%69 = bitcast i8* %68 to %Class.IO* (%Class.IO*, %Class.Int*)*
	%70 = load %Class.Array*, %Class.Array** %1
	%71 = call i8* @malloc(i32 12)
	%72 = bitcast i8* %71 to %Class.Int*
	%73 = call %Class.Int* @Int.init(%Class.Int* %72)
	%74 = getelementptr %Class.Int, %Class.Int* %72, i32 0, i32 1
	store i32 1, i32* %74
	%75 = getelementptr %Class.Int, %Class.Int* %72, i32 0, i32 1
	%76 = load i32, i32* %75
	%77 = getelementptr %Class.Array, %Class.Array* %70, i32 0, i32 1
	%78 = load i32, i32* %77
	%79 = icmp slt i32 %76, 0
	%80 = icmp sge i32 %76, %78
	%81 = or i1 %79, %80
	br i1 %81, label %array_access_error_0x14b4240, label %array_access_ok_0x14b4240

array_assign_error_0x14b4180:
	%82 = bitcast [33 x i8]* @array_bounds_error to i8*
	%83 = call i32 (i8*, ...) @printf(i8* %82)
	call void @exit(i32 1)
	unreachable

array_access_ok_0x14b4240:
	%84 = getelementptr %Class.Array, %Class.Array* %70, i32 0, i32 2
	%85 = load i8*, i8** %84
	%86 = bitcast i8* %85 to i8**
	%87 = getelementptr i8*, i8** %86, i32 %76
	%88 = load i8*, i8** %87
	%89 = bitcast i8* %88 to %Class.Int*
	%90 = call %Class.IO* %69(%Class.IO* %63, %Class.Int* %89)
	%91 = call i8* @malloc(i32 12)
	%92 = bitcast i8* %91 to %Class.Int*
	%93 = call %Class.Int* @Int.init(%Class.Int* %92)
	%94 = getelementptr %Class.Int, %Class.Int* %92, i32 0, i32 1
	store i32 0, i32* %94
	ret %Class.Int* %92

array_access_error_0x14b4240:
	%95 = bitcast [33 x i8]* @array_bounds_error to i8*
	%96 = call i32 (i8*, ...) @printf(i8* %95)
	call void @exit(i32 1)
	unreachable
}

declare i8* @malloc(i32 %size)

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
	%7 = call i8* @malloc(i32 12)
	%8 = bitcast i8* %7 to %Class.Int*
	%9 = call %Class.Int* @Int.init(%Class.Int* %8)
	%10 = getelementptr %Class.Int, %Class.Int* %8, i32 0, i32 1
	store i32 10, i32* %10
	%11 = getelementptr %Class.Int, %Class.Int* %8, i32 0, i32 1
	%12 = load i32, i32* %11
	%13 = call i8* @malloc(i32 16)
	%14 = bitcast i8* %13 to %Class.Array*
	%15 = call %Class.Array* @Array.init(%Class.Array* %14)
	%16 = getelementptr %Class.Array, %Class.Array* %14, i32 0, i32 1
	store i32 %12, i32* %16
	%17 = mul i32 %12, 8
	%18 = call i8* @malloc(i32 %17)
	%19 = getelementptr %Class.Array, %Class.Array* %14, i32 0, i32 2
	store i8* %18, i8** %19
	%20 = alloca i32
	store i32 0, i32* %20
	br label %array_init_cond

array_init_cond:
	%21 = load i32, i32* %20
	%22 = icmp slt i32 %21, %12
	br i1 %22, label %array_init_body, label %array_init_exit

array_init_body:
	%23 = load i32, i32* %20
	%24 = bitcast i8* %18 to i8**
	%25 = getelementptr i8*, i8** %24, i32 %23
	store i8* null, i8** %25
	%26 = add i32 %23, 1
	store i32 %26, i32* %20
	br label %array_init_cond

array_init_exit:
	store %Class.Array* %14, %Class.Array** %3
	ret %Class.Main* %self
}
