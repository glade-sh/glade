public class Nc002 {
  public static void m() {
    Nce q; List<Account> l = [SELECT Id FROM Account WHERE NumberOfEmployees = :q];
  }
}
