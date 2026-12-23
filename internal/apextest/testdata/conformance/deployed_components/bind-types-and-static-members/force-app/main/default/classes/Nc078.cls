public class Nc078 {
  public static void m() {
    Boolean q; List<Account> l = [SELECT Id FROM Account WHERE Id IN :q];
  }
}
