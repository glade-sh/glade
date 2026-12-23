public class Ns02 {
  public void m() {
    List<SObject> o = [SELECT toLabel(Subject) su FROM Event];
  }
}
