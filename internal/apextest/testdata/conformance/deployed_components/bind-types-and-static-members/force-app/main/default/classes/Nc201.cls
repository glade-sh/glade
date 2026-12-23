public class Nc201 {
  public static void m() {
    Long q; List<Account> l = [SELECT Id FROM Account LIMIT :q];
  }
}
