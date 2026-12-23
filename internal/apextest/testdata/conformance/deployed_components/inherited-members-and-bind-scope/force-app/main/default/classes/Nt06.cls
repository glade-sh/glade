public class Nt06 {
  public void m(Account q) {
    List<SObject> o = [SELECT Id FROM Contact WHERE Id = :q];
  }
}
