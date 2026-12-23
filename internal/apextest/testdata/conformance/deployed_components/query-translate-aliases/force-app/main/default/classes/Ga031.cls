public class Ga031 {
  public static void m() {
    List<SObject> l = [SELECT toLabel(DeveloperName) FROM RecordType];
  }
}
