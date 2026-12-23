public class Ns14 {
  public void m() {
    List<SObject> o = [SELECT toLabel(Subject) z FROM Case];
  }
}
