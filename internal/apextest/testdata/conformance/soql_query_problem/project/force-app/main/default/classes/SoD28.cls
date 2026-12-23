public class SoD28 {
  public static void run() {
    Account a; Integer i; String s;
    List<SObject> r = [SELECT Id FROM Account WHERE Name = 5 OR Name = 'b'];
  }
}
