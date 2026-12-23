public class Nc193 {
  public static void m() {
    Double q; List<Account> l = [SELECT Id FROM Account WHERE IsDeleted = :q];
  }
}
