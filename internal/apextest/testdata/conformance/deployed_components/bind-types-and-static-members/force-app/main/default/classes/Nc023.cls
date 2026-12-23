public class Nc023 {
  public static void m() {
    Ncx q; List<Account> l = [SELECT Id FROM Account WHERE Id IN :q];
  }
}
