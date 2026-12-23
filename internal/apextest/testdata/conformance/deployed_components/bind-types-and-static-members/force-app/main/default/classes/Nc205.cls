public class Nc205 {
  public static void m() {
    Long q; List<Account> l = [SELECT Id FROM Account WHERE Name = :q];
  }
}
