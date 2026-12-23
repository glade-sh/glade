public class Ns17 {
  public void m() {
    List<SObject> o = [SELECT toLabel(Field) z FROM CaseHistory];
  }
}
