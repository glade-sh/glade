public class GuOver {
  static void s(Zork z) { }
  static void s(SObject o) { }
  static void t(Zork z) { }
  static void t(Account o) { }
  static void u(SObject o) { }
  static void v(Account o) { }
  static void run() {
    s([SELECT Id FROM Account LIMIT 1]);
    t([SELECT Id FROM Account LIMIT 1]);
    u([SELECT Id FROM Account LIMIT 1]);
    v([SELECT Id FROM Account LIMIT 1]);
  }
}
