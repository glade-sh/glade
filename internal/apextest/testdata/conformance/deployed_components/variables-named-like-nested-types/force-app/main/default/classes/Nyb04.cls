public class Nyb04 {
  static Nyb04.Inn inn; Nyb04.Obj obj;
  class Inn { Integer v; Integer im() { return 1; } }
  class Obj { Integer v; Integer im() { return 1; } }
  void m() {
    Object o = Obj.v;
  }
}
