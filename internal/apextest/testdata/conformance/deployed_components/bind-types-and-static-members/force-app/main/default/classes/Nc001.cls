public class Nc001 {
  public static void m() {
    Nce q; List<Account> l = [SELECT Id FROM Account WHERE Id IN :q];
  }
}
