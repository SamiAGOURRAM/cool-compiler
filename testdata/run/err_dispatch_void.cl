-- expect-exit: 1
-- expect-stderr: err_dispatch_void.cl:5: runtime error: dispatch of out_string to void
class Main {
  main() : Object {
    let io : IO in io.out_string("never")
  };
};
