(* = compares Int, Bool and String by value, other objects by identity. *)
class P {};

class Main inherits IO {
  check(b : Bool) : Object { if b then out_string("T") else out_string("F") fi };
  main() : Object {
    let o1 : Object <- 5, o2 : Object <- 5, o3 : Object <- 6, p : P <- new P, q : P <- new P, r : P in {
      check(o1 = o2);
      check(o1 = o3);
      check(p = q);
      check(p = p);
      check(r = r);
      check(isvoid r);
      check("ab" = "a".concat("b"));
      check(o1 = p);
      out_string("\n");
    }
  };
};
