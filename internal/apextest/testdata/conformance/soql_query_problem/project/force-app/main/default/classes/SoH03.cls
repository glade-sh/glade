public class SoH03 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT count(Id) FROM Account WHERE Zork__r.Name = 'a' GROUP BY Nope__c];
  }
}
