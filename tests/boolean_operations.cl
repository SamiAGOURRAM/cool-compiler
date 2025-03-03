class Main {
    io : IO <- new IO;
   main() : Int {
      {
         let a : Bool <- true,
             b : Bool <- false
         in {
            io.out_string("AND: ");
            if a & b then io.out_string("true") else io.out_string("false") fi;
            io.out_string("\nOR: ");
            if a | b then io.out_string("true") else io.out_string("false") fi;
            io.out_string("\nNOT: ");
            if not a then io.out_string("true") else io.out_string("false") fi;
            0;
         };
      }
   };
};