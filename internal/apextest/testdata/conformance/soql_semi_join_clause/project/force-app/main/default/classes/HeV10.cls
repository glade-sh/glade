public class HeV10 {
  static void a(Integer n, Boolean b) {
    switch on [SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1)].size() { when 1 { n = 1; } }
  }
}
