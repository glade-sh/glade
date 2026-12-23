public class Ns01 {
  public void m() {
    List<SObject> o = [SELECT Id FROM Task WHERE toLabel(Subject) = 'Call'];
  }
}
