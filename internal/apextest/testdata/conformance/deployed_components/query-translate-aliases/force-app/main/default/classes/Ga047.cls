public class Ga047 {
  public static void m() {
    List<SObject> l = [SELECT toLabel(Account.Phone) z FROM Contact];
  }
}
