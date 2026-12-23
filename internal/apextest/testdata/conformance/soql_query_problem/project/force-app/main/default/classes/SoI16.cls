public class SoI16 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT Phone, count(Id) FROM Account WHERE Id = :zork GROUP BY Name];
  }
}
