public class Nc057 {
  public static void m() {
    Decimal q; List<Account> l = [SELECT Id FROM Account WHERE NumberOfEmployees = :q];
  }
}
