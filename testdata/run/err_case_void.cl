-- expect-exit: 1
-- expect-stderr: err_case_void.cl:6: runtime error: case on void
class Main {
  x : Main;
  main() : Object {
    case x of m : Main => 1; esac
  };
};
