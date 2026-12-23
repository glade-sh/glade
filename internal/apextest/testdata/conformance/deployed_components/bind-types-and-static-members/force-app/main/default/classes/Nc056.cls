public class Nc056 {
  public static void m() {
    Decimal q; List<Account> l = [SELECT Id FROM Account WHERE Id IN :q];
  }
}
