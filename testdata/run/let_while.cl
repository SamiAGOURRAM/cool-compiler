class Main inherits IO {
  main() : Object {
    let i : Int <- 0, sum : Int in {
      while i < 5 loop { sum <- sum + i; i <- i + 1; } pool;
      out_int(sum); out_string("\n");
      let i : Int <- 100 in out_int(i);       -- shadows the outer i
      out_string("\n");
      out_int(i); out_string("\n");
      let a : Int <- 1, b : Int <- a + 1, a : Int <- b * 10 in {
        out_int(a); out_string(" "); out_int(b); out_string("\n");
      };
      if isvoid (while false loop 0 pool) then out_string("while is void\n") else out_string("?\n") fi;
      out_int(let y : Int <- 3 in y * y + 1); out_string("\n");
    }
  };
};
