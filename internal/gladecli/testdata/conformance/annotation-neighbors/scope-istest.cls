@IsTest
private class Probe {
  @AuraEnabled(scope='global') public static String scoped() { return 'ok'; }
  @IsTest static void testProbe() { System.assertEquals('ok', scoped()); }
}
