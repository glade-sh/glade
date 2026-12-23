public class Nc094 {
  public static void m() {
    Object q; List<Account> l = [SELECT Id FROM Account WHERE IsDeleted = :q];
  }
}
