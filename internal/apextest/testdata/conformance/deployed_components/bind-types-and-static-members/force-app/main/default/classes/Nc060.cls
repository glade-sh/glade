public class Nc060 {
  public static void m() {
    Decimal q; List<Account> l = [SELECT Id FROM Account WHERE CreatedDate = :q];
  }
}
