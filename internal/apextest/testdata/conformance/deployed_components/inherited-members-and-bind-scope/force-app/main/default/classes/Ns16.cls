public class Ns16 {
  public void m() {
    List<SObject> o = [SELECT toLabel(OldValue) z FROM CaseHistory];
  }
}
