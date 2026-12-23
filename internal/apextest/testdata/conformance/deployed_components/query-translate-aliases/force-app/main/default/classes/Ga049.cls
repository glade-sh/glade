public class Ga049 {
  public static void m() {
    List<SObject> l = [SELECT (SELECT toLabel(Phone) z FROM Contacts) FROM Account];
  }
}
