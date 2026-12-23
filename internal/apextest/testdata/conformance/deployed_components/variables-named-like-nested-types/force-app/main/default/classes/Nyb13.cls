public class Nyb13 {
  static Nyb13.Inn inn; Nyb13.Obj obj;
  class Inn { Integer v; Integer im() { return 1; } }
  class Obj { Integer v; Integer im() { return 1; } }
  void m() {
    Object o = Nyb13.Obj.nope();
  }
}
