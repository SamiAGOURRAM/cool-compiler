class Main {
    io : IO <- new IO;
             a : Int <- 10;
   main() : Int {
      {
            io.out_int(a / 0);
            0;
      }
   };
};