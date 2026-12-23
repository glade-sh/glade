public class Ns15 {
  public void m() {
    List<SObject> o = [SELECT toLabel(Subject) z FROM EmailMessage];
  }
}
