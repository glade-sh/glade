public class HnS01 {
  static List<Account> go(Integer n, Boolean b) {
    switch on n { when 1 { return [SELECT Id FROM Account WHERE Id IN (SELECT AccountId FROM Contact LIMIT 1)]; } when else { return null; } }
  }
}
