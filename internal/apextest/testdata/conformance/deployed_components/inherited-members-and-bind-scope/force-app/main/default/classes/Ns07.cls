public class Ns07 {
  public void m() {
    List<SObject> o = [SELECT toLabel(Salutation) FROM Contact];
  }
}
