class Main {
    io : IO <- new IO ; 
    arr : Array[Int] <- new Array[Int](10);
    main() : Int {
        {
        arr[0] <- 1;
        arr[1] <- arr[0];
        io.out_int(arr[1]);
        0
			}
		};
};