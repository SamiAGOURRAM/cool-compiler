class Main {
    io : IO <- new IO;
   main() : Int {
      {
         let 
             n : Int <- 15,
             a : Int <- 0,
             b : Int <- 1,
             i : Int <- 0,
             temp : Int
         in {
            io.out_string("Fibonacci Sequence up to ");
            io.out_int(n);
            io.out_string(" terms:\n");
            
            while i < n loop {
               io.out_int(a);
               io.out_string(" ");
               
               temp <- a;
               a <- b;
               b <- temp + b;
               i <- i + 1;
            } pool;
            
            0;
         };
      }
   };
};