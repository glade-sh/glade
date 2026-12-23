public class Nc039 {
  public static void m() {
    String q; List<Account> l = [SELECT Id FROM Account WHERE IsDeleted = :q];
  }
}
