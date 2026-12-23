public class SoG4 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<List<SObject>> r = [FIND :s RETURNING Account(Id), Contact(Nope__c)];
  }
}
