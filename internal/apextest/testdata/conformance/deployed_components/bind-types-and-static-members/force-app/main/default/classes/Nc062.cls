public class Nc062 {
  public static void m() {
    Decimal q; List<Account> l = [SELECT Id FROM Account WHERE Name = :q];
  }
}
