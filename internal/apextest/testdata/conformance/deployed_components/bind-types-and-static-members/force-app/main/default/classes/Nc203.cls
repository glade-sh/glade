public class Nc203 {
  public static void m() {
    Long q; List<Account> l = [SELECT Id FROM Account WHERE CreatedDate = :q];
  }
}
