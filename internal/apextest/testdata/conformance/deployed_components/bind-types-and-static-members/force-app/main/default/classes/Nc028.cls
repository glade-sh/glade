public class Nc028 {
  public static void m() {
    Ncx q; List<Account> l = [SELECT Id FROM Account WHERE IsDeleted = :q];
  }
}
