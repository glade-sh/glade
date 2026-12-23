public class Nya00 {
  static Nya00.Inn inn; Nya00.Obj obj;
  class Inn { Integer v; Integer im() { return 1; } }
  class Obj { Integer v; Integer im() { return 1; } }
  static void m() {
    Object o = Inn.v;
  }
}
