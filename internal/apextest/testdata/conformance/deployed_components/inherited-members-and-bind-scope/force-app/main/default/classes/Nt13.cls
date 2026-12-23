public class Nt13 {
  public void m(Contact q) {
    List<SObject> o = [SELECT Id FROM Contact WHERE AccountId = :q];
  }
}
