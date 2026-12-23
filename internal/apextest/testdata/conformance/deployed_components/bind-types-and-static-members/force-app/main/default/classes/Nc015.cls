public class Nc015 {
  public static void m() {
    Nci q; List<Account> l = [SELECT Id FROM Account LIMIT 1 OFFSET :q];
  }
}
