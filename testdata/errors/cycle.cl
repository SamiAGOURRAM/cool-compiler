class Main { main() : Int { 0 }; };
class X inherits Y {};                  -- error: 2: class X is part of an inheritance cycle
class Y inherits X {};
