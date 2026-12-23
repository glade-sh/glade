public class Nc191 {
  public static void m() {
    Double q; List<Account> l = [SELECT Id FROM Account LIMIT 1 OFFSET :q];
  }
}
