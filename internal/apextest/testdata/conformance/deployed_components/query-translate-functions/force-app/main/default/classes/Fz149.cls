public class Fz149 {
  public static void m() {
    List<RecordType> l = [SELECT toLabel(Name), toLabel(Description) FROM RecordType];
  }
}
