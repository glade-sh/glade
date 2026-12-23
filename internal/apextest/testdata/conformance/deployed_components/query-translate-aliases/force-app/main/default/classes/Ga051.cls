public class Ga051 {
  public static void m() {
    List<SObject> l = [SELECT toLabel(Id) FROM Account];
  }
}
