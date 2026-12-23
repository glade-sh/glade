public class Nc061 {
  public static void m() {
    Decimal q; List<Account> l = [SELECT Id FROM Account WHERE IsDeleted = :q];
  }
}
