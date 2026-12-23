public class Nc200 {
  public static void m() {
    Long q; List<Account> l = [SELECT Id FROM Account WHERE NumberOfEmployees = :q];
  }
}
