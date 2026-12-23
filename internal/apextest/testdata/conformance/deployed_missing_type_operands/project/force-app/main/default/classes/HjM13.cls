public class HjM13 {
  static List<SObject> z() { return null; }
  static void go() {
    System.runAs(z()) { }
  }
}
