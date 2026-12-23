public class Nc084 {
  public static void m() {
    Boolean q; List<Account> l = [SELECT Id FROM Account WHERE Name = :q];
  }
}
