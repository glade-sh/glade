public class Nyb08 {
  static Nyb08.Inn inn; Nyb08.Obj obj;
  class Inn { Integer v; Integer im() { return 1; } }
  class Obj { Integer v; Integer im() { return 1; } }
  void m() {
    Object o = Nyb08.Inn.v;
  }
}
