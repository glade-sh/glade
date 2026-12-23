public class Nt05 {
  public void m(Account q) {
    List<SObject> o = [SELECT Id FROM Account WHERE Id = :q];
  }
}
