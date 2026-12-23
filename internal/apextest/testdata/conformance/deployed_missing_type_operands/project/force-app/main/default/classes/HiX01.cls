@IsTest
private class HiX01 {
  static Zork z;
  static String str(Zork z) { return null; }
  @IsTest static void go() {
    System.runAs(str(z)) { }
  }
}
