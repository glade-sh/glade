public class Nc012 {
  public static void m() {
    Nci q; List<Account> l = [SELECT Id FROM Account WHERE Id IN :q];
  }
}
