public class Ga040 {
  public static void m() {
    List<SObject> l = [SELECT toLabel(Field) z FROM AccountHistory];
  }
}
