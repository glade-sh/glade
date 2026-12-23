public class Nt08 {
  public void m(Account q) {
    List<SObject> o = [SELECT Id FROM Account WHERE Name = :q];
  }
}
