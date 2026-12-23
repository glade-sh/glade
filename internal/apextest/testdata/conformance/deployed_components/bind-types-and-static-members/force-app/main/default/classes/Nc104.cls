public class Nc104 {
  public static void m() {
    SObject q; List<Account> l = [SELECT Id FROM Account WHERE CreatedDate = :q];
  }
}
