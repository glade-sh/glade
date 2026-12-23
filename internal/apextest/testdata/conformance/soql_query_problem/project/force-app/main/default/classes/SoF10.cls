public class SoF10 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT Id FROM Account WHERE CALENDAR_YEAR(CreatedDate) = 2020 AND Nope__c = 'c'];
  }
}
