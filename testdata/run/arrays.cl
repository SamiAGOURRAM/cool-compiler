(* Array extension: Array[T], new Array[T](n), a[i], a[i] <- v, length(). *)
class Main inherits IO {
  main() : Object {
    let a : Array[Int] <- new Array[Int](5), s : Array[String] <- new Array[String](2),
        flags : Array[Bool] <- new Array[Bool](3), i : Int <- 0, b : Array[Int] in {
      while i < a.length() loop { a[i] <- i * i; i <- i + 1; } pool;
      out_int(a[4] + a[3]); out_string("\n");
      b <- a.copy();                                   -- a copy owns its elements
      b[0] <- 99;
      out_int(a[0]); out_string(" "); out_int(b[0]); out_string("\n");
      out_int(s[1].length()); out_string("\n");        -- String elements start as ""
      s[0] <- "x";
      out_string(s[0].concat(s[1])); out_string("\n");
      flags[2] <- true;
      if flags[2] then out_string("set") else out_string("unset") fi;
      if flags[0] then out_string(" set\n") else out_string(" unset\n") fi;
      out_string(a.type_name()); out_string("\n");
      let grid : Array[Array[Int]] <- new Array[Array[Int]](2) in {
        grid[1] <- new Array[Int](3);
        grid[1][2] <- 7;
        out_int(grid[1][2]); out_string("\n");
        if isvoid grid[0] then out_string("void row\n") else out_string("row\n") fi;
      };
    }
  };
};
