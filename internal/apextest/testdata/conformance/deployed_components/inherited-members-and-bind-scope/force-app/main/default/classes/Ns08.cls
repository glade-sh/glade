public class Ns08 {
  public void m() {
    List<SObject> o = [SELECT toLabel(Type) FROM Event];
  }
}
