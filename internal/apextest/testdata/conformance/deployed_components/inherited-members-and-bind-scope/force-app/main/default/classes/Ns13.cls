public class Ns13 {
  public void m() {
    List<SObject> o = [SELECT toLabel(Division) z FROM User];
  }
}
