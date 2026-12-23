public class Nyb05 {
  static Nyb05.Inn inn; Nyb05.Obj obj;
  class Inn { Integer v; Integer im() { return 1; } }
  class Obj { Integer v; Integer im() { return 1; } }
  void m() {
    Object o = Obj.im();
  }
}
