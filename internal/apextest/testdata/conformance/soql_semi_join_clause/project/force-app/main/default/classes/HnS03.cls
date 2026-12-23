public class HnS03 {
  static List<Account> go(Integer n, Boolean b) {
    System.runAs(new User()) { return [SELECT Id FROM Account WHERE Id IN (SELECT AccountId FROM Contact LIMIT 1)]; }
    return null;
  }
}
