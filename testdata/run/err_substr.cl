-- expect-exit: 1
-- expect-stderr: runtime error: substr out of range
class Main inherits IO {
  main() : Object { out_string("abc".substr(2, 5)) };
};
