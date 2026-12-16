(* Inheritance, dynamic and static dispatch, attribute initialization. *)
class A {
  x : Int <- 1;
  name() : String { "A" };
  who() : String { name() };
  getx() : Int { x };
  setx(v : Int) : SELF_TYPE { { x <- v; self; } };
};

class B inherits A {
  y : Int <- getx() + 10;   -- runs after the initializers of A
  name() : String { "B" };
  gety() : Int { y };
};

class C inherits B {
  name() : String { "C" };
};

class Main inherits IO {
  a : A;
  s : String;
  n : Int;
  b : Bool;
  line(s : String) : Object { out_string(s.concat("\n")) };
  main() : Object {
    let x : A <- new B, c : C <- new C in {
      line(x.name());
      line(x.who());
      line(x@A.name());          -- static dispatch runs A's method
      line(c@B.name());
      line(c@A.who());           -- A's who, which dispatches name() dynamically
      out_int(c.gety()); line("");
      out_int(c.setx(5).getx()); line("");
      out_int(c.gety()); line("");
      if isvoid a then line("a is void") else line("a is set") fi;
      out_int(s.length()); line("");
      out_int(n); line("");
      if b then line("true") else line("false") fi;
      line(x.type_name());
      line(c.type_name());
    }
  };
};
