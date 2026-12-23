public class SoD39 {
  public static void run() {
    Account a; Integer i; String s;
    List<SObject> r = [SELECT Id FROM Account WHERE Name = 'a' AND Name = 'b' LIMIT 1 OFFSET 1 ALL ROWS];
  }
}
