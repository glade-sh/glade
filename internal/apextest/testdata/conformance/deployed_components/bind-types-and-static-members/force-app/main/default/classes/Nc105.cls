public class Nc105 {
  public static void m() {
    SObject q; List<Account> l = [SELECT Id FROM Account WHERE IsDeleted = :q];
  }
}
