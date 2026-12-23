public class Nc209 {
  public static void m() {
    Ncx q; List<Account> l = [SELECT Id FROM Account WHERE Id NOT IN :q];
  }
}
