public class Nc045 {
  public static void m() {
    Id q; List<Account> l = [SELECT Id FROM Account WHERE Id IN :q];
  }
}
