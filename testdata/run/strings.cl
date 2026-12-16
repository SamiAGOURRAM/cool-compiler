class Main inherits IO {
  main() : Object {
    let s : String <- "hello", t : String in {
      out_int(s.length()); out_string("\n");
      out_string(s.concat(" world")); out_string("\n");
      out_string(s.substr(1, 3)); out_string("\n");
      out_string(s.substr(5, 0)); out_string("|\n");
      out_int(t.length()); out_string("\n");                -- a String starts as ""
      if s = "hel".concat("lo") then out_string("equal\n") else out_string("different\n") fi;
      if s = "Hello" then out_string("equal\n") else out_string("different\n") fi;
      out_string("q:\"\\ \x end\n");                        -- \x is x
      out_string(s.type_name()); out_string("\n");
      out_string(5.type_name().concat(true.type_name())); out_string("\n");
      out_string(self.type_name()); out_string("\n");
    }
  };
};
