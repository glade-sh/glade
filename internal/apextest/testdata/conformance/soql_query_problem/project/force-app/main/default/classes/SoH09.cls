public class SoH09 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT Id, (SELECT Id FROM Zorks__r) FROM Account WHERE Zork__r.Name = 'a'];
  }
}
