public class Nc079 {
  public static void m() {
    Boolean q; List<Account> l = [SELECT Id FROM Account WHERE NumberOfEmployees = :q];
  }
}
