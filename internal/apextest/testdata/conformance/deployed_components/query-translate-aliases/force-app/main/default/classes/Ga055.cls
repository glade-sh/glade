public class Ga055 {
  public static void m() {
    List<SObject> l = [SELECT toLabel(OwnerId) FROM Account];
  }
}
