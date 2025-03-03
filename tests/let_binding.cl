class Main {
    io : IO <- new IO;
   main() : Int {
      {
            let x : Int <- 5,
                y : Int in {
               y <- x * 2;
               io.out_string("x = ");
               io.out_int(x);
               io.out_string("y = ");
               io.out_int(y);
            };
            
            let s : String in {
               s <- "Default initialized";
               io.out_string("\ns = ");
               io.out_string(s);
            };
         0;
      }
   };
};
