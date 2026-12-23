public class Ns05 {
  public void m() {
    List<SObject> o = [SELECT toLabel(Status) FROM Task];
  }
}
