public class SwpAuraOverloads {
  @AuraEnabled
  public static String ping(String s) { return 'str:' + s; }
  @AuraEnabled
  public static String ping(Integer i) { return 'int:' + i; }
}
