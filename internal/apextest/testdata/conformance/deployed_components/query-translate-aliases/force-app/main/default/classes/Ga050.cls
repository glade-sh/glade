public class Ga050 {
  public static void m() {
    List<SObject> l = [SELECT toLabel(CreatedDate) FROM Account];
  }
}
