public class HjM11 {
  static User z() { return null; }
  static void go() {
    System.runAs(z()) { }
  }
}
