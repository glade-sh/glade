public class Nc199 {
  public static void m() {
    Long q; List<Account> l = [SELECT Id FROM Account WHERE Id IN :q];
  }
}
