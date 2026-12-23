public class Nt14 {
  public void m(List<Account> q) {
    List<SObject> o = [SELECT Id FROM Contact WHERE AccountId IN :q];
  }
}
