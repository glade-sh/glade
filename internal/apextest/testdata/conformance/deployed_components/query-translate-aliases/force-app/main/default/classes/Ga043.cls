public class Ga043 {
  public static void m() {
    List<SObject> l = [SELECT toLabel(Phone) z FROM Account];
  }
}
