public class Ga029 {
  public static void m() {
    List<SObject> l = [SELECT toLabel(Description) z FROM RecordType];
  }
}
