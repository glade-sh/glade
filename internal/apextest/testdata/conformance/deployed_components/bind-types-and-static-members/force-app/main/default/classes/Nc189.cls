public class Nc189 {
  public static void m() {
    Double q; List<Account> l = [SELECT Id FROM Account WHERE NumberOfEmployees = :q];
  }
}
