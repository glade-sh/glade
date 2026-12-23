@IsTest
private class HiX02 {
  static Zork z;
  static String str(Zork z) { return null; }
  @IsTest static void go() {
    System.runAs(z == null) { }
  }
}
