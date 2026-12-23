public class HjM07 {
  static SObject z() { return null; }
  static void go() {
    System.runAs(z()) { }
  }
}
