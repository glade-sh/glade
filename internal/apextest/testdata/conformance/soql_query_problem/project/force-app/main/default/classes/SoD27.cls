public class SoD27 {
  public static void run() {
    Account a; Integer i; String s;
    List<SObject> r = [SELECT Id FROM Account WHERE Description = 'a' OR Name = 'b'];
  }
}
