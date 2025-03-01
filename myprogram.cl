
class B {

    method_string() : String {
        "sami";
    };
};

class Main inherits B{
    method_string () : String{
        "not hello"
    }; 
    io : IO <- new IO;
    main() : Int {
                {
                    io.out_string(self.method_string());
                0;
                }
    };
};
