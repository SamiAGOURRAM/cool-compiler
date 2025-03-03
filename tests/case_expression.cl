class A {};
class B inherits A {};
class C inherits B {};

class Main {
    io : IO <- new IO;
    a : A; 
   main() : Int {
      {
         case a of
         a : A => io.out_string("It's an A\n");
         b : B => io.out_string("It's a B\n");
         c : C => io.out_string("It's a C\n");
      esac
         0;
      }
   };
};