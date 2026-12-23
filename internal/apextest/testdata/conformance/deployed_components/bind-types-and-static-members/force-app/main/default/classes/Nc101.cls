public class Nc101 {
  public static void m() {
    SObject q; List<Account> l = [SELECT Id FROM Account WHERE NumberOfEmployees = :q];
  }
}
