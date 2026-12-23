public class HnS04 {
  static List<Account> go(Integer n, Boolean b) {
    try { n = 1; } finally { return [SELECT Id FROM Account WHERE Id IN (SELECT AccountId FROM Contact LIMIT 1)]; }
  }
}
