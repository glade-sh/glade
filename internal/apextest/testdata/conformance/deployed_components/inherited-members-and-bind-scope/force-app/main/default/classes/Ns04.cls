public class Ns04 {
  public void m() {
    List<SObject> o = [SELECT Id FROM Event WHERE toLabel(Subject) = 'Call'];
  }
}
