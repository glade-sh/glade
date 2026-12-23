public class HjM12 {
  static Version z() { return null; }
  static void go() {
    System.runAs(z()) { }
  }
}
