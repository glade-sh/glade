public class SoF36 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT Id FROM Account USING SCOPE mine WHERE Nope__c = 'a'];
  }
}
