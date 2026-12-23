public class Ga052 {
  public static void m() {
    List<SObject> l = [SELECT toLabel(IsDeleted) FROM Account];
  }
}
