public class Fq16 {
  public static void m() {
    List<RecordType> l = [SELECT Id FROM RecordType WHERE toLabel(Name) = 'x'];
  }
}
