public class Nc035 {
  public static void m() {
    String q; List<Account> l = [SELECT Id FROM Account WHERE NumberOfEmployees = :q];
  }
}
