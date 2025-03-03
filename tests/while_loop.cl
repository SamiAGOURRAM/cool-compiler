class Main {
    io : IO <- new IO;
   main() : Int {
      {
         let 
             count : Int <- 0
         in {
            io.out_string("Counting to 5:\n");
            while count < 5 loop {
               io.out_int(count);
               io.out_string("\n");
               count <- count + 1;
            } pool;
            0;
         };
      }
   };
};