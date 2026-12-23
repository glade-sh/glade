public class SoI14 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT count(Name), Name FROM Account WHERE Nope__c = 'a' GROUP BY Name];
  }
}
