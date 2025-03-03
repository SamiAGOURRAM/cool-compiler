class Main {
    io : IO <- new IO;
   main() : Int {
      {
         let 
             x : Int <- 10
         in {
            if x < 5 then
               io.out_string("x is less than 5")
            else if x = 10 then
               io.out_string("x is exactly 10")
            else
               io.out_string("x is greater than 5 but not 10")
            fi fi;
            0;
         };
      }
   };
};