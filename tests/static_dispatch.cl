class A {
   method() : String { "A's method" };
};

class B inherits A {
   method() : String { "B's method" };
   
   test() : String { self.method() };
   
   test_static() : String { self@A.method() };
};

class Main {
    io : IO <- new IO;
    b : B <- new B;
   main() : Int {
      {
        
            io.out_string("Dynamic dispatch: ");
            io.out_string(b.test());
            io.out_string("\nStatic dispatch: ");
            io.out_string(b.test_static());
            0;
      }
   };
};