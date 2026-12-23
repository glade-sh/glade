public class Nc102 {
  public static void m() {
    SObject q; List<Account> l = [SELECT Id FROM Account LIMIT :q];
  }
}
