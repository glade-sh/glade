public class Rm01 {
  public static void m() {
    List<Account> l = [SELECT (SELECT Id FROM Zorks__r) FROM Account WHERE Id = null LIMIT 1];
  }
}
