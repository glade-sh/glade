public class HjM08 {
  static Contact z() { return null; }
  static void go() {
    System.runAs(z()) { }
  }
}
