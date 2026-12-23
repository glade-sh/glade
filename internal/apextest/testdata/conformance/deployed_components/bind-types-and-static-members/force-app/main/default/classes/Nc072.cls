public class Nc072 {
  public static void m() {
    Date q; List<Account> l = [SELECT Id FROM Account WHERE IsDeleted = :q];
  }
}
