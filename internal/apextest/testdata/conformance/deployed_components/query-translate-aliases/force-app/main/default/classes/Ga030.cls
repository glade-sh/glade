public class Ga030 {
  public static void m() {
    List<SObject> l = [SELECT toLabel(SobjectType) FROM RecordType];
  }
}
