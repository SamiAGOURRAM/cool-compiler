class A { f() : Int { 1 }; };
class B inherits A {};
class Main inherits IO {
  x : Int;
  main() : Object {
    {
      y;                                     -- error: 7: undefined name y
      x <- "s";                              -- error: 8: cannot assign a value of type String to x of type Int
      if 1 then 2 else 3 fi;                 -- error: 9: if condition has type Int, not Bool
      "a" + 1;                               -- error: 10: operands of + have types String and Int
      1 = "a";                               -- error: 11: cannot compare Int with String
      self.nope();                           -- error: 12: class Main has no method nope
      out_int(1, 2);                         -- error: 13: method out_int takes 1 arguments, but 2 were given
      out_int("s");                          -- error: 14: argument 1 of out_int has type String
      self <- new Main;                      -- error: 15: cannot assign to self
      let z : Int <- "s" in z;               -- error: 16: let variable z has type Int, but its initializer has type String
      case 1 of a : Int => 1; b : Int => 2; esac;   -- error: 17: two case branches have type Int
      (new A)@B.f();                         -- error: 18: static dispatch to B, but the receiver has type A
      not 1;                                 -- error: 19: operand of not has type Int
      new Undefined;                         -- error: 20: new of undefined class Undefined
      while 1 loop 0 pool;                   -- error: 21: loop condition has type Int
      let a : Array[Int] <- new Array[Int](2) in a["x"];   -- error: 22: array index has type String
      x[0];                                  -- error: 23: indexing a value of type Int
    }
  };
  bad() : Int { "s" };                       -- error: 26: method bad returns Int, but its body has type String
};
