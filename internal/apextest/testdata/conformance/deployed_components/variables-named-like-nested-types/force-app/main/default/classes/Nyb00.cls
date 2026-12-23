public class Nyb00 {
  static Nyb00.Inn inn; Nyb00.Obj obj;
  class Inn { Integer v; Integer im() { return 1; } }
  class Obj { Integer v; Integer im() { return 1; } }
  void m() {
    Object o = Inn.v;
  }
}
