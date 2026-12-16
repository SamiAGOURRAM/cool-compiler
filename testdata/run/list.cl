(* A linked list, recursion. *)
class List {
  isNil() : Bool { true };
  head() : Int { { abort(); 0; } };
  tail() : List { { abort(); self; } };
  cons(i : Int) : List { (new Cons).init(i, self) };
};

class Cons inherits List {
  car : Int;
  cdr : List;
  isNil() : Bool { false };
  head() : Int { car };
  tail() : List { cdr };
  init(i : Int, rest : List) : List { { car <- i; cdr <- rest; self; } };
};

class Main inherits IO {
  print(l : List) : Object {
    if l.isNil() then out_string("\n") else { out_int(l.head()); out_string(" "); print(l.tail()); } fi
  };
  fact(n : Int) : Int { if n = 0 then 1 else n * fact(n - 1) fi };
  fib(n : Int) : Int { if n < 2 then n else fib(n - 1) + fib(n - 2) fi };
  main() : Object {
    let l : List <- new List, i : Int <- 1 in {
      while i <= 5 loop { l <- l.cons(i * i); i <- i + 1; } pool;
      print(l);
      out_int(fact(10)); out_string("\n");
      out_int(fib(20)); out_string("\n");
    }
  };
};
