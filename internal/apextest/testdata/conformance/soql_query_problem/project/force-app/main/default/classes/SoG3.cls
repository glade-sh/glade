public class SoG3 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<List<SObject>> r = [FIND 'a' IN ALL FIELDS RETURNING Account(Id,Name ORDER BY Nope__c)];
  }
}
