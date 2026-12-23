public class Nt11 {
  public void m(Map<Id,Account> q) {
    List<SObject> o = [SELECT Id FROM Account WHERE Id IN :q];
  }
}
