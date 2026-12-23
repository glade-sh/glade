@IsTest
private class HiX00 {
  static Zork z;
  static String str(Zork z) { return null; }
  @IsTest static void go() {
    System.runAs(z) { Integer q = 'a'; }
  }
}
