public class Nt07 {
  public void m(Contact q) {
    List<SObject> o = [SELECT Id FROM Account WHERE Id = :q];
  }
}
