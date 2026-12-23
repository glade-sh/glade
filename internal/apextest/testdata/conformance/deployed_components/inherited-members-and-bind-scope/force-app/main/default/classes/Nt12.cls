public class Nt12 {
  public void m(Account q) {
    List<SObject> o = [SELECT Id FROM Contact WHERE AccountId = :q];
  }
}
