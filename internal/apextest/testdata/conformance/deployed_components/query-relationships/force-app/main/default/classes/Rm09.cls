public class Rm09 {
  public static void m() {
    List<Account> l = [SELECT Id, (SELECT Id FROM Quotes), (SELECT Id FROM Zorks__r) FROM Account];
  }
}
