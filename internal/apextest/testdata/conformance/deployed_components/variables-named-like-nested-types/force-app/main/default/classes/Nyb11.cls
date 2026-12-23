public class Nyb11 {
  static Nyb11.Inn inn; Nyb11.Obj obj;
  class Inn { Integer v; Integer im() { return 1; } }
  class Obj { Integer v; Integer im() { return 1; } }
  void m() {
    Object o = Nyb11.Obj.v;
  }
}
