public class SoG2 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<List<SObject>> r = [FIND 'a' RETURNING Account(Id WHERE Name = 'a' AND Nope__c = 'b')];
  }
}
