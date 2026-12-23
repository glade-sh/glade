public class Nya08 {
  static Nya08.Inn inn; Nya08.Obj obj;
  class Inn { Integer v; Integer im() { return 1; } }
  class Obj { Integer v; Integer im() { return 1; } }
  static void m() {
    Object o = Nya08.Inn.v;
  }
}
