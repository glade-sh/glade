public class Ns03 {
  public void m() {
    List<SObject> o = [SELECT toLabel(Subject) FROM Task];
  }
}
