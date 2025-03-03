class Main {
    io : IO <- new IO;
   factorial(n : Int) : Int {
      if n <= 1 then 1 else n * self.factorial(n-1) fi;
   };
   
   main() : Int {
      {
         let 
             i : Int <- 0
         in {
            io.out_string("Factorial Calculator\n");
            while i <= 10 loop {
               io.out_int(self.factorial(i));
               i <- i + 1;
            } pool;
            0;
         };
      }
   };
};