public class SoH23 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT Phone, count(Id) FROM Account WHERE Zork__r.Name = 'a' GROUP BY Name];
  }
}
