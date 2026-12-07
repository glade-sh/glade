public class Probe {
  @AuraEnabled public static String ping(String s) { return s; }
  @AuraEnabled public static String ping(Integer i) { return ''; }
  public static String ping(Boolean b) { return ''; }
}
