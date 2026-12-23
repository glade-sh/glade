public class Ga046 {
  public static void m() {
    List<SObject> l = [SELECT toLabel(Account.Phone) FROM Contact];
  }
}
