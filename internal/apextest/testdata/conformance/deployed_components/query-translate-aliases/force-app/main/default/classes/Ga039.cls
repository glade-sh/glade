public class Ga039 {
  public static void m() {
    List<SObject> l = [SELECT toLabel(RecordType.Name) z FROM Contact];
  }
}
