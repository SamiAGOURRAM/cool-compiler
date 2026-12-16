-- expect-exit: 1
-- expect-stderr: err_bounds.cl:8: runtime error: array index out of bounds
class Main inherits IO {
  main() : Object {
    let a : Array[Int] <- new Array[Int](3) in {
      a[2] <- 1;
      out_string("ok\n");
      a[~1];
    }
  };
};
