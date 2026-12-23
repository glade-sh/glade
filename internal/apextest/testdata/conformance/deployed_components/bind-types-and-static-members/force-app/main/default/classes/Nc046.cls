public class Nc046 {
  public static void m() {
    Id q; List<Account> l = [SELECT Id FROM Account WHERE NumberOfEmployees = :q];
  }
}
