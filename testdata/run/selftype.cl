class Counter {
  n : Int;
  inc() : SELF_TYPE { { n <- n + 1; self; } };
  get() : Int { n };
  clone() : SELF_TYPE { copy() };
  fresh() : SELF_TYPE { new SELF_TYPE };
};

class Sub inherits Counter {
  label() : String { "sub" };
};

class Main inherits IO {
  main() : Object {
    let s : Sub <- new Sub, t : Sub in {
      s.inc().inc().inc();
      t <- s.clone();
      s.inc();
      out_int(s.get()); out_string(" ");
      out_int(t.get()); out_string(" ");
      out_string(t.label()); out_string(" ");
      out_int(s.fresh().get()); out_string(" ");
      out_string(s.fresh().type_name()); out_string("\n");
      out_int(41.copy() + 1); out_string(" ");          -- copy() on an Int gives an Int
      if true.copy() then out_string("yes\n") else out_string("no\n") fi;
    }
  };
};
