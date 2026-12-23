public class SoD20 {
  public static void run() {
    Account a; Integer i; String s;
    List<SObject> r = [SELECT Id FROM Account WHERE Zork__r.Name = 'a' AND Name = 'b'];
  }
}
