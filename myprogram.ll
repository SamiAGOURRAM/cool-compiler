%Class.Array = type { i8*, i32, i8* }
%Class.String = type { i8*, i8* }
%Class.Bool = type { i8*, i1 }
%Class.Main = type { i8*, %Class.IO*, %Class.Array* }
%Class.Object = type { i8* }
%Class.IO = type { i8* }
%Class.Int = type { i8*, i32 }

@vtable_Array = constant [1 x i8*] [i8* bitcast (void (%Class.Object*)* @Object.abort to i8*)]
@.str.printf_int = global [3 x i8] c"%d\0A"
@abort_msg = global [23 x i8] c"ERROR: Program aborted\0A"
@case_abort_msg = global [26 x i8] c"ERROR: Case match failed!\0A"
@div_zero_msg = global [24 x i8] c"ERROR: Division by zero\0A"
@vtable_Object = global [1 x i8*] [i8* bitcast (void (%Class.Object*)* @Object.abort to i8*)]
@vtable_Int = global [1 x i8*] [i8* bitcast (void (%Class.Object*)* @Object.abort to i8*)]
@vtable_Bool = global [1 x i8*] [i8* bitcast (void (%Class.Object*)* @Object.abort to i8*)]
@vtable_String = global [3 x i8*] [i8* bitcast (void (%Class.Object*)* @Object.abort to i8*), i8* bitcast (%Class.String* (%Class.String*, %Class.String*)* @String.concat to i8*), i8* bitcast (%Class.Int* (%Class.String*)* @String.length to i8*)]
@vtable_IO = global [3 x i8*] [i8* bitcast (void (%Class.Object*)* @Object.abort to i8*), i8* bitcast (%Class.IO* (%Class.IO*, %Class.Int*)* @IO.out_int to i8*), i8* bitcast (%Class.IO* (%Class.IO*, %Class.String*)* @IO.out_string to i8*)]
@vtable_Main = constant [2 x i8*] [i8* bitcast (void (%Class.Object*)* @Object.abort to i8*), i8* bitcast (%Class.Int* (%Class.Main*)* @Main.main to i8*)]
@array_bounds_error = global [33 x i8] c"ERROR: Array index out of bounds\0A"
@.str.12 = global [17 x i8] c"First element : \00"
@.str.13 = global [18 x i8] c"Second element : \00"
@.str.14 = global [26 x i8] c"Sum of the two element : \00"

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
	store i32 64, i32* %12
	%13 = getelementptr %Class.Array, %Class.Array* %2, i32 0, i32 1
	%14 = load i32, i32* %13
	%15 = icmp slt i32 %8, 0
	%16 = icmp sge i32 %8, %14
	%17 = or i1 %15, %16
	br i1 %17, label %array_assign_error_0x140000ba140, label %array_assign_ok_0x140000ba140

array_assign_ok_0x140000ba140:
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
	%30 = call i8* @malloc(i32 12)
	%31 = bitcast i8* %30 to %Class.Int*
	%32 = call %Class.Int* @Int.init(%Class.Int* %31)
	%33 = getelementptr %Class.Int, %Class.Int* %31, i32 0, i32 1
	store i32 34, i32* %33
	%34 = getelementptr %Class.Array, %Class.Array* %23, i32 0, i32 1
	%35 = load i32, i32* %34
	%36 = icmp slt i32 %29, 0
	%37 = icmp sge i32 %29, %35
	%38 = or i1 %36, %37
	br i1 %38, label %array_assign_error_0x140000ba1e0, label %array_assign_ok_0x140000ba1e0

array_assign_error_0x140000ba140:
	%39 = bitcast [33 x i8]* @array_bounds_error to i8*
	%40 = call i32 (i8*, ...) @printf(i8* %39)
	call void @exit(i32 1)
	unreachable

array_assign_ok_0x140000ba1e0:
	%41 = getelementptr %Class.Array, %Class.Array* %23, i32 0, i32 2
	%42 = load i8*, i8** %41
	%43 = bitcast i8* %42 to i8**
	%44 = getelementptr i8*, i8** %43, i32 %29
	%45 = bitcast %Class.Int* %31 to i8*
	store i8* %45, i8** %44
	%46 = load %Class.IO*, %Class.IO** %0
	%47 = getelementptr %Class.IO, %Class.IO* %46, i32 0, i32 0
	%48 = load i8*, i8** %47
	%49 = bitcast i8* %48 to i8**
	%50 = getelementptr i8*, i8** %49, i32 2
	%51 = load i8*, i8** %50
	%52 = bitcast i8* %51 to %Class.IO* (%Class.IO*, %Class.String*)*
	%53 = call i8* @malloc(i32 16)
	%54 = bitcast i8* %53 to %Class.String*
	%55 = call %Class.String* @String.init(%Class.String* %54)
	%56 = getelementptr %Class.String, %Class.String* %54, i32 0, i32 1
	%57 = bitcast [17 x i8]* @.str.12 to i8*
	store i8* %57, i8** %56
	%58 = call %Class.IO* %52(%Class.IO* %46, %Class.String* %54)
	%59 = load %Class.IO*, %Class.IO** %0
	%60 = getelementptr %Class.IO, %Class.IO* %59, i32 0, i32 0
	%61 = load i8*, i8** %60
	%62 = bitcast i8* %61 to i8**
	%63 = getelementptr i8*, i8** %62, i32 1
	%64 = load i8*, i8** %63
	%65 = bitcast i8* %64 to %Class.IO* (%Class.IO*, %Class.Int*)*
	%66 = load %Class.Array*, %Class.Array** %1
	%67 = call i8* @malloc(i32 12)
	%68 = bitcast i8* %67 to %Class.Int*
	%69 = call %Class.Int* @Int.init(%Class.Int* %68)
	%70 = getelementptr %Class.Int, %Class.Int* %68, i32 0, i32 1
	store i32 0, i32* %70
	%71 = getelementptr %Class.Int, %Class.Int* %68, i32 0, i32 1
	%72 = load i32, i32* %71
	%73 = getelementptr %Class.Array, %Class.Array* %66, i32 0, i32 1
	%74 = load i32, i32* %73
	%75 = icmp slt i32 %72, 0
	%76 = icmp sge i32 %72, %74
	%77 = or i1 %75, %76
	br i1 %77, label %array_access_error_0x140000ba230, label %array_access_ok_0x140000ba230

array_assign_error_0x140000ba1e0:
	%78 = bitcast [33 x i8]* @array_bounds_error to i8*
	%79 = call i32 (i8*, ...) @printf(i8* %78)
	call void @exit(i32 1)
	unreachable

array_access_ok_0x140000ba230:
	%80 = getelementptr %Class.Array, %Class.Array* %66, i32 0, i32 2
	%81 = load i8*, i8** %80
	%82 = bitcast i8* %81 to i8**
	%83 = getelementptr i8*, i8** %82, i32 %72
	%84 = load i8*, i8** %83
	%85 = bitcast i8* %84 to %Class.Int*
	%86 = call %Class.IO* %65(%Class.IO* %59, %Class.Int* %85)
	%87 = load %Class.IO*, %Class.IO** %0
	%88 = getelementptr %Class.IO, %Class.IO* %87, i32 0, i32 0
	%89 = load i8*, i8** %88
	%90 = bitcast i8* %89 to i8**
	%91 = getelementptr i8*, i8** %90, i32 2
	%92 = load i8*, i8** %91
	%93 = bitcast i8* %92 to %Class.IO* (%Class.IO*, %Class.String*)*
	%94 = call i8* @malloc(i32 16)
	%95 = bitcast i8* %94 to %Class.String*
	%96 = call %Class.String* @String.init(%Class.String* %95)
	%97 = getelementptr %Class.String, %Class.String* %95, i32 0, i32 1
	%98 = bitcast [18 x i8]* @.str.13 to i8*
	store i8* %98, i8** %97
	%99 = call %Class.IO* %93(%Class.IO* %87, %Class.String* %95)
	%100 = load %Class.IO*, %Class.IO** %0
	%101 = getelementptr %Class.IO, %Class.IO* %100, i32 0, i32 0
	%102 = load i8*, i8** %101
	%103 = bitcast i8* %102 to i8**
	%104 = getelementptr i8*, i8** %103, i32 1
	%105 = load i8*, i8** %104
	%106 = bitcast i8* %105 to %Class.IO* (%Class.IO*, %Class.Int*)*
	%107 = load %Class.Array*, %Class.Array** %1
	%108 = call i8* @malloc(i32 12)
	%109 = bitcast i8* %108 to %Class.Int*
	%110 = call %Class.Int* @Int.init(%Class.Int* %109)
	%111 = getelementptr %Class.Int, %Class.Int* %109, i32 0, i32 1
	store i32 1, i32* %111
	%112 = getelementptr %Class.Int, %Class.Int* %109, i32 0, i32 1
	%113 = load i32, i32* %112
	%114 = getelementptr %Class.Array, %Class.Array* %107, i32 0, i32 1
	%115 = load i32, i32* %114
	%116 = icmp slt i32 %113, 0
	%117 = icmp sge i32 %113, %115
	%118 = or i1 %116, %117
	br i1 %118, label %array_access_error_0x140000ba280, label %array_access_ok_0x140000ba280

array_access_error_0x140000ba230:
	%119 = bitcast [33 x i8]* @array_bounds_error to i8*
	%120 = call i32 (i8*, ...) @printf(i8* %119)
	call void @exit(i32 1)
	unreachable

array_access_ok_0x140000ba280:
	%121 = getelementptr %Class.Array, %Class.Array* %107, i32 0, i32 2
	%122 = load i8*, i8** %121
	%123 = bitcast i8* %122 to i8**
	%124 = getelementptr i8*, i8** %123, i32 %113
	%125 = load i8*, i8** %124
	%126 = bitcast i8* %125 to %Class.Int*
	%127 = call %Class.IO* %106(%Class.IO* %100, %Class.Int* %126)
	%128 = load %Class.IO*, %Class.IO** %0
	%129 = getelementptr %Class.IO, %Class.IO* %128, i32 0, i32 0
	%130 = load i8*, i8** %129
	%131 = bitcast i8* %130 to i8**
	%132 = getelementptr i8*, i8** %131, i32 2
	%133 = load i8*, i8** %132
	%134 = bitcast i8* %133 to %Class.IO* (%Class.IO*, %Class.String*)*
	%135 = call i8* @malloc(i32 16)
	%136 = bitcast i8* %135 to %Class.String*
	%137 = call %Class.String* @String.init(%Class.String* %136)
	%138 = getelementptr %Class.String, %Class.String* %136, i32 0, i32 1
	%139 = bitcast [26 x i8]* @.str.14 to i8*
	store i8* %139, i8** %138
	%140 = call %Class.IO* %134(%Class.IO* %128, %Class.String* %136)
	%141 = load %Class.IO*, %Class.IO** %0
	%142 = getelementptr %Class.IO, %Class.IO* %141, i32 0, i32 0
	%143 = load i8*, i8** %142
	%144 = bitcast i8* %143 to i8**
	%145 = getelementptr i8*, i8** %144, i32 1
	%146 = load i8*, i8** %145
	%147 = bitcast i8* %146 to %Class.IO* (%Class.IO*, %Class.Int*)*
	%148 = load %Class.Array*, %Class.Array** %1
	%149 = call i8* @malloc(i32 12)
	%150 = bitcast i8* %149 to %Class.Int*
	%151 = call %Class.Int* @Int.init(%Class.Int* %150)
	%152 = getelementptr %Class.Int, %Class.Int* %150, i32 0, i32 1
	store i32 1, i32* %152
	%153 = getelementptr %Class.Int, %Class.Int* %150, i32 0, i32 1
	%154 = load i32, i32* %153
	%155 = getelementptr %Class.Array, %Class.Array* %148, i32 0, i32 1
	%156 = load i32, i32* %155
	%157 = icmp slt i32 %154, 0
	%158 = icmp sge i32 %154, %156
	%159 = or i1 %157, %158
	br i1 %159, label %array_access_error_0x140000ba2d0, label %array_access_ok_0x140000ba2d0

array_access_error_0x140000ba280:
	%160 = bitcast [33 x i8]* @array_bounds_error to i8*
	%161 = call i32 (i8*, ...) @printf(i8* %160)
	call void @exit(i32 1)
	unreachable

array_access_ok_0x140000ba2d0:
	%162 = getelementptr %Class.Array, %Class.Array* %148, i32 0, i32 2
	%163 = load i8*, i8** %162
	%164 = bitcast i8* %163 to i8**
	%165 = getelementptr i8*, i8** %164, i32 %154
	%166 = load i8*, i8** %165
	%167 = bitcast i8* %166 to %Class.Int*
	%168 = load %Class.Array*, %Class.Array** %1
	%169 = call i8* @malloc(i32 12)
	%170 = bitcast i8* %169 to %Class.Int*
	%171 = call %Class.Int* @Int.init(%Class.Int* %170)
	%172 = getelementptr %Class.Int, %Class.Int* %170, i32 0, i32 1
	store i32 0, i32* %172
	%173 = getelementptr %Class.Int, %Class.Int* %170, i32 0, i32 1
	%174 = load i32, i32* %173
	%175 = getelementptr %Class.Array, %Class.Array* %168, i32 0, i32 1
	%176 = load i32, i32* %175
	%177 = icmp slt i32 %174, 0
	%178 = icmp sge i32 %174, %176
	%179 = or i1 %177, %178
	br i1 %179, label %array_access_error_0x140000ba320, label %array_access_ok_0x140000ba320

array_access_error_0x140000ba2d0:
	%180 = bitcast [33 x i8]* @array_bounds_error to i8*
	%181 = call i32 (i8*, ...) @printf(i8* %180)
	call void @exit(i32 1)
	unreachable

array_access_ok_0x140000ba320:
	%182 = getelementptr %Class.Array, %Class.Array* %168, i32 0, i32 2
	%183 = load i8*, i8** %182
	%184 = bitcast i8* %183 to i8**
	%185 = getelementptr i8*, i8** %184, i32 %174
	%186 = load i8*, i8** %185
	%187 = bitcast i8* %186 to %Class.Int*
	%188 = getelementptr %Class.Int, %Class.Int* %167, i32 0, i32 1
	%189 = load i32, i32* %188
	%190 = getelementptr %Class.Int, %Class.Int* %187, i32 0, i32 1
	%191 = load i32, i32* %190
	%192 = add i32 %189, %191
	%193 = call i8* @malloc(i32 12)
	%194 = bitcast i8* %193 to %Class.Int*
	%195 = call %Class.Int* @Int.init(%Class.Int* %194)
	%196 = getelementptr %Class.Int, %Class.Int* %194, i32 0, i32 1
	store i32 %192, i32* %196
	%197 = call %Class.IO* %147(%Class.IO* %141, %Class.Int* %194)
	%198 = call i8* @malloc(i32 12)
	%199 = bitcast i8* %198 to %Class.Int*
	%200 = call %Class.Int* @Int.init(%Class.Int* %199)
	%201 = getelementptr %Class.Int, %Class.Int* %199, i32 0, i32 1
	store i32 0, i32* %201
	ret %Class.Int* %199

array_access_error_0x140000ba320:
	%202 = bitcast [33 x i8]* @array_bounds_error to i8*
	%203 = call i32 (i8*, ...) @printf(i8* %202)
	call void @exit(i32 1)
	unreachable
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
	%7 = call i8* @malloc(i32 12)
	%8 = bitcast i8* %7 to %Class.Int*
	%9 = call %Class.Int* @Int.init(%Class.Int* %8)
	%10 = getelementptr %Class.Int, %Class.Int* %8, i32 0, i32 1
	store i32 7, i32* %10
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
