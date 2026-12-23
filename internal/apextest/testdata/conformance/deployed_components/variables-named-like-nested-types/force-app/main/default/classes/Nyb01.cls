public class Nyb01 {
  static Nyb01.Inn inn; Nyb01.Obj obj;
  class Inn { Integer v; Integer im() { return 1; } }
  class Obj { Integer v; Integer im() { return 1; } }
  void m() {
    Object o = Inn.im();
  }
}
