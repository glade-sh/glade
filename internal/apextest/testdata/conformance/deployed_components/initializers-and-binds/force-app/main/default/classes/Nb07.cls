public class Nb07 {
  public static void m() {
    List<Account> l = [SELECT FORMAT(CALENDAR_YEAR(CreatedDate)) f FROM Account];
  }
}
