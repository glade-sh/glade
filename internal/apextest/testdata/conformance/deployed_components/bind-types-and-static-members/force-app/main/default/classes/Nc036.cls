public class Nc036 {
  public static void m() {
    String q; List<Account> l = [SELECT Id FROM Account LIMIT :q];
  }
}
