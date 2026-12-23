public class Nc071 {
  public static void m() {
    Date q; List<Account> l = [SELECT Id FROM Account WHERE CreatedDate = :q];
  }
}
