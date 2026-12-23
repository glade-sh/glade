public class Ns12 {
  public void m() {
    List<SObject> o = [SELECT toLabel(TimeZoneSidKey) z FROM User];
  }
}
