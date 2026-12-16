class A inherits Int {};                -- error: 1: class A cannot inherit from Int
class B inherits Nowhere {};            -- error: 2: class B inherits from undefined class Nowhere
class String {};                        -- error: 3: cannot redefine basic class String
class Main { main() : Int { 0 }; };
class Main { main() : Int { 1 }; };     -- error: 5: class Main is defined twice
