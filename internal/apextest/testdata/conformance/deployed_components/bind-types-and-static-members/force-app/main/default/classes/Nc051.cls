public class Nc051 {
  public static void m() {
    Id q; List<Account> l = [SELECT Id FROM Account WHERE Name = :q];
  }
}
