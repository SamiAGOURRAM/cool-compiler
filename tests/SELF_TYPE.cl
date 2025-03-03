class Counter {
   count : Int <- 0;
   
   increment() : SELF_TYPE {
      {
         count <- count + 1;
         self;
      }
   };
   
   get_count() : Int { count };
};

class Main {
c : Counter <- new Counter; 
io : IO <- new IO;

   main() : Int {
      {
            c.increment().increment().increment();
            io.out_string("Count is: ");
            io.out_int(c.get_count());
            0;
      }
   };
};