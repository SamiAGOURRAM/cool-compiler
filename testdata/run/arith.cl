(* Arithmetic, precedence, overflow and comparisons. *)
class Main inherits IO {
  print(n : Int) : Object { { out_int(n); out_string("\n"); } };
  main() : Object {
    {
      print(1 + 2 * 3);
      print((1 + 2) * 3);
      print(10 - 4 - 3);
      print(20 / 3);
      print(~20 / 3);
      print(7 - ~3);
      print(~(2 + 3) * 2);
      print(2147483647 + 1);          -- wraps around
      print(~2147483647 - 1);
      (let m : Int <- ~2147483647 - 1 in print(m / ~1));
      if 3 < 4 then out_string("lt\n") else out_string("ge\n") fi;
      if 4 <= 4 then out_string("le\n") else out_string("gt\n") fi;
      if not 3 = 4 then out_string("ne\n") else out_string("eq\n") fi;   -- not (3 = 4)
      if not true then out_string("bad\n") else out_string("not ok\n") fi;
      print(if isvoid self then 1 else 0 fi);
    }
  };
};
