public class Nya12 {
  static Nya12.Inn inn; Nya12.Obj obj;
  class Inn { Integer v; Integer im() { return 1; } }
  class Obj { Integer v; Integer im() { return 1; } }
  static void m() {
    Object o = Nya12.Obj.nope;
  }
}
