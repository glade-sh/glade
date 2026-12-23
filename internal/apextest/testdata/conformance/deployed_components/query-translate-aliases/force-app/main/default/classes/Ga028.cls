public class Ga028 {
  public static void m() {
    List<SObject> l = [SELECT toLabel(Name) z FROM RecordType];
  }
}
