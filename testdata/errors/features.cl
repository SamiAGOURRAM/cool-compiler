class A {
  x : Int;
  f(a : Int) : Int { a };
  g() : Object { self };
};
class B inherits A {
  x : String;                            -- error: 7: attribute x is already defined in a parent of class B
  f(a : String) : Int { 0 };             -- error: 8: parameter a of method f has type String, but the overridden method has Int
  g() : Int { 0 };                       -- error: 9: method g returns Int, but the overridden method returns Object
  self : Int;                            -- error: 10: an attribute cannot be named self
  h(a : Int, a : Int) : Int { 0 };       -- error: 11: parameter a is defined twice
  k(s : SELF_TYPE) : Int { 0 };          -- error: 12: parameter s cannot have type SELF_TYPE
  m() : Nowhere { 0 };                   -- error: 13: method m has undefined return type Nowhere
  m() : Int { 0 };                       -- error: 14: method m is defined twice
};
class Main { main(x : Int) : Int { 0 }; };   -- error: 16: method main must take no parameters
