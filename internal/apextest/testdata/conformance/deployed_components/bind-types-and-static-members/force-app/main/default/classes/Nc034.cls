public class Nc034 {
  public static void m() {
    String q; List<Account> l = [SELECT Id FROM Account WHERE Id IN :q];
  }
}
