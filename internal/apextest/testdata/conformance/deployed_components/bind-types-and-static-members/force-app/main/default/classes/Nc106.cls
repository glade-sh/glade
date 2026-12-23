public class Nc106 {
  public static void m() {
    SObject q; List<Account> l = [SELECT Id FROM Account WHERE Name = :q];
  }
}
