public class Fn32 {
  public static void m() {
    List<Account> l = [SELECT Id FROM Account WHERE DISTANCE(BillingAddress, GEOLOCATION(1, 2), 'mi') < 20];
  }
}
