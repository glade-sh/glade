public class Walk {
  public static Integer five() { return 5; }
  public static void m(List<Cedar__c> rows) { for (Cedar__c row : rows) { row.Code__c = 'x'; } update rows; }
}
