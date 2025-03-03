class Main {
   io : IO <- new IO;
   arr : Array[Int] <- new Array[Int](7);
   
   main() : Int {
      {
            -- Add some elements
            arr[0] <- 64;
            arr[1] <- 34;
            io.out_string("First element : ");
            io.out_int(arr[0]);
            io.out_string("Second element : ");
            io.out_int(arr[1]);
            io.out_string("Sum of the two element : ");
            io.out_int(arr[1] + arr[0]);
         0;
      }
   };
};