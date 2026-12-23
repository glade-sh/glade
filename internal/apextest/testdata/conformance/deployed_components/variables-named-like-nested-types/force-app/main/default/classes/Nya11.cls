public class Nya11 {
  static Nya11.Inn inn; Nya11.Obj obj;
  class Inn { Integer v; Integer im() { return 1; } }
  class Obj { Integer v; Integer im() { return 1; } }
  static void m() {
    Object o = Nya11.Obj.v;
  }
}
