public class Nc111 {
  public static void m() {
    Contact q; List<Account> l = [SELECT Id FROM Account WHERE Id IN :q];
  }
}
