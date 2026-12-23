public class Nc050 {
  public static void m() {
    Id q; List<Account> l = [SELECT Id FROM Account WHERE IsDeleted = :q];
  }
}
