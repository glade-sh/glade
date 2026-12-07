@IsTest
private class Probe {
  @AuraEnabled public static String ping(String s) { return s; }
  @AuraEnabled public static String ping(Integer i) { return ''; }
  public static String ping(Boolean b) { return ''; }
  @IsTest static void testProbe() { System.assertEquals('x', ping('x')); }
}
