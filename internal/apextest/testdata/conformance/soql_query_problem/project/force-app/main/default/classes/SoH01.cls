public class SoH01 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT Id FROM Account WHERE Nope__c = 'a' AND Zork__r.Name = 'b'];
  }
}
