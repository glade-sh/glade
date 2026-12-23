public class HnS00 {
  static List<Account> go(Integer n, Boolean b) {
    if (b) try { n = 1; } finally { throw new DmlException(); } else return [SELECT Id FROM Account WHERE Id IN (SELECT AccountId FROM Contact LIMIT 1)];
  }
}
