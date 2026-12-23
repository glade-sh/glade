public class Nc006 {
  public static void m() {
    Nce q; List<Account> l = [SELECT Id FROM Account WHERE IsDeleted = :q];
  }
}
