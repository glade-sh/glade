public class Nc083 {
  public static void m() {
    Boolean q; List<Account> l = [SELECT Id FROM Account WHERE IsDeleted = :q];
  }
}
