public class SoG1 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = Database.query('SELECT Nope__c FROM Account'); for (Account q : [SELECT Id FROM Account WHERE Name = 'a' AND Nope__c = 'b']) { }
  }
}
