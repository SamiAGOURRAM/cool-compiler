-- expect-exit: 1
-- expect-stderr: err_case.cl:5: runtime error: no case branch matches class Int
class Main inherits IO {
  main() : Object {
    case 5 of
      s : String => out_string(s);
      b : Bool => out_string("bool");
    esac
  };
};
