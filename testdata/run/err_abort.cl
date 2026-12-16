-- expect-exit: 1
-- expect-stderr: Abort called from class Main
class Main inherits IO {
  main() : Object { { out_string("start\n"); abort(); out_string("never\n"); } };
};
