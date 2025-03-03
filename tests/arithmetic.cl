class Main {
    io : IO <- new IO
   main() : Int {
      {
         let a : Int <- 10,
             b : Int <- 5
         in {
            io.out_string("Addition: ");
            io.out_int(a + b);
            io.out_string("Subtraction: ");
            io.out_int(a - b);
            io.out_string("Multiplication: ");
            io.out_int(a * b);
            io.out_string("Division: ");
            io.out_int(a / b);
            0;
         };
      }
   };
};