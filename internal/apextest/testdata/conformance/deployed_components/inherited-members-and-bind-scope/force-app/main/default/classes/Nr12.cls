public class Nr12 {
  Integer n = 5;
  public void m(List<Long> ls) {
    System.runAs(new User()) { Long n = 1; } List<Account> a = [SELECT Id FROM Account LIMIT :n];
  }
}
