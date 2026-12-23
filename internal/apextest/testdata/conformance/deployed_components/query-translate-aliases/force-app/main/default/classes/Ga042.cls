public class Ga042 {
  public static void m() {
    List<SObject> l = [SELECT toLabel(Phone) FROM Account];
  }
}
