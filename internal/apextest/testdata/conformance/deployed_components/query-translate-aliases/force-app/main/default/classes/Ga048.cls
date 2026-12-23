public class Ga048 {
  public static void m() {
    List<SObject> l = [SELECT (SELECT toLabel(Phone) FROM Contacts) FROM Account];
  }
}
