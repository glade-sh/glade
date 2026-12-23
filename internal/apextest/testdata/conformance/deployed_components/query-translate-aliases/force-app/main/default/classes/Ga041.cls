public class Ga041 {
  public static void m() {
    List<SObject> l = [SELECT toLabel(Field) FROM AccountHistory];
  }
}
