public class Nc133 {
  public static void m() {
    Map<Id,Account> q; List<Account> l = [SELECT Id FROM Account WHERE Id IN :q];
  }
}
