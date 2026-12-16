class A {};
class B inherits A {};
class C inherits B {};

class Main inherits IO {
  kind(o : Object) : String {
    case o of
      a : A => "A";
      b : B => "B";
      i : Int => "Int ".concat(if i < 0 then "negative" else "positive" fi);
      s : String => "String ".concat(s);
      x : Bool => if x then "true" else "false" fi;
      o : Object => "Object";
    esac
  };
  main() : Object {
    {
      out_string(kind(new A)); out_string("\n");
      out_string(kind(new B)); out_string("\n");
      out_string(kind(new C)); out_string("\n");   -- the closest branch: B
      out_string(kind(42)); out_string("\n");
      out_string(kind(~3)); out_string("\n");
      out_string(kind("hi")); out_string("\n");
      out_string(kind(false)); out_string("\n");
      out_string(kind(self)); out_string("\n");
      out_int(case 7 of n : Int => n * 2; esac); out_string("\n");
    }
  };
};
