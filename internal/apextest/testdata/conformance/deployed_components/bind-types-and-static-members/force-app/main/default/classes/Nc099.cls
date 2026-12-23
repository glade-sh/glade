public class Nc099 {
  public static void m() {
    SObject q; List<Account> l = [SELECT Id FROM Account WHERE Id = :q];
  }
}
