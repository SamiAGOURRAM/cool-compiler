class Main inherits IO {
  main() : Object {
    let name : String <- in_string(), n : Int <- in_int(), m : Int <- in_int() in {
      out_string("Hello, ".concat(name).concat("!\n"));
      out_int(n + m); out_string("\n");             -- in_int reads the number at the start of a line
      out_string(in_string().concat("|")); out_string("\n");
    }
  };
};
