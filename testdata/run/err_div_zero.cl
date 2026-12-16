-- expect-exit: 1
-- expect-stderr: err_div_zero.cl:7: runtime error: division by zero
class Main inherits IO {
  main() : Object {
    {
      out_string("before\n");
      out_int(1 / (2 - 2));
      out_string("after\n");
    }
  };
};
