public class Nc204 {
  public static void m() {
    Long q; List<Account> l = [SELECT Id FROM Account WHERE IsDeleted = :q];
  }
}
