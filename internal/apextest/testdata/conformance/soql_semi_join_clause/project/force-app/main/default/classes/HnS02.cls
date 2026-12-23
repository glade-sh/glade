public class HnS02 {
  static List<Account> go(Integer n, Boolean b) {
    System.runAs(new User()) { return [SELECT Id FROM Account WHERE Id IN (SELECT AccountId FROM Contact LIMIT 1)]; }
  }
}
