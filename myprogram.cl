class Main {
    io : IO <- new IO;
                    main() : Int {
                        {
                            let i : Int <- 5 in {
                                while (0< i) loop
                                {
                                    i <- i - 1;
                                    io.out_int(i)
                                }
                                pool;
                                i
                            };
                        }
                    };
                };
