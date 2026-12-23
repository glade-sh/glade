public class Nc067 {
  public static void m() {
    Date q; List<Account> l = [SELECT Id FROM Account WHERE Id IN :q];
  }
}
