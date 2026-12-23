public class Rm07 {
  public static void m() {
    for (Account a : [SELECT Id, (SELECT Id FROM Quotes) FROM Account]) { }
  }
}
