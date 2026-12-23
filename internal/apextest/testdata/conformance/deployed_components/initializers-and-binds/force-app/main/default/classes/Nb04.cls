public class Nb04 {
  public static void m() {
    List<Account> l = [SELECT convertCurrency(CALENDAR_YEAR(CreatedDate)) f FROM Account];
  }
}
