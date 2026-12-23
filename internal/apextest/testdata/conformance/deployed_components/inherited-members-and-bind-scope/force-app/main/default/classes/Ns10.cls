public class Ns10 {
  public void m() {
    List<SObject> o = [SELECT toLabel(Title) z FROM Contact];
  }
}
