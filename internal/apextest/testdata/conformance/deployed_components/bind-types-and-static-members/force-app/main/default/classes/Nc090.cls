public class Nc090 {
  public static void m() {
    Object q; List<Account> l = [SELECT Id FROM Account WHERE NumberOfEmployees = :q];
  }
}
