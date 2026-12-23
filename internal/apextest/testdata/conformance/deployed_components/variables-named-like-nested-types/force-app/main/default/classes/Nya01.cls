public class Nya01 {
  static Nya01.Inn inn; Nya01.Obj obj;
  class Inn { Integer v; Integer im() { return 1; } }
  class Obj { Integer v; Integer im() { return 1; } }
  static void m() {
    Object o = Inn.im();
  }
}
