class Main {
    io : IO <- new IO;
    arr : Array[Int] <- new Array[Int](10);
   test_division(x : Int, y : Int) : IO {
    {
         io.out_string("Testing division ");
         io.out_int(x / y);
      }
   };
   
   test_array( index : Int) : IO {
     {
         io.out_string("Testing array access at index ");
         io.out_int(index);
         io.out_int(arr[index]);
      }
   };
   
   main() : Int {
      {
         let 
             arr : Array[Int] <- new Array[Int](3)
         in {
            -- Add some elements to the array
            arr[0] <- 10;
            arr[1] <- 20;
            arr[2] <- 30;
            
            -- Test valid operations
            self.test_division(10, 2);
            self.test_array(1);
            
            -- Test division by zero (should trigger runtime error)
            io.out_string("About to test division by zero...\n");
            self.test_division(10, 0);
            
            -- Test array out of bounds (should trigger runtime error)
            io.out_string("About to test array out of bounds...\n");
            self.test_array(5);
            
            0;
         };
      }
   };
};