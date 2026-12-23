public class Ns00 {
  public void m() {
    List<SObject> o = [SELECT toLabel(Subject) su FROM Task];
  }
}
