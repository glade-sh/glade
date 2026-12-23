public class Nya13 {
  static Nya13.Inn inn; Nya13.Obj obj;
  class Inn { Integer v; Integer im() { return 1; } }
  class Obj { Integer v; Integer im() { return 1; } }
  static void m() {
    Object o = Nya13.Obj.nope();
  }
}
