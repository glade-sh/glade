public class Ga045 {
  public static void m() {
    List<SObject> l = [SELECT toLabel(Owner.Name) FROM Account];
  }
}
