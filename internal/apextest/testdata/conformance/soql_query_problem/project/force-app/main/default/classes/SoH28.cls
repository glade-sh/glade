public class SoH28 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT Zork__r.Name, count(Id) FROM Account GROUP BY Zork__r.Name];
  }
}
