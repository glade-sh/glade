public class Nc024 {
  public static void m() {
    Ncx q; List<Account> l = [SELECT Id FROM Account WHERE NumberOfEmployees = :q];
  }
}
