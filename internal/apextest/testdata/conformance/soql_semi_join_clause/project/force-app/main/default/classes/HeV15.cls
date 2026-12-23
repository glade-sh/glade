public class HeV15 {
  static void a(Integer n, Boolean b) {
    if (b) throw [SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1) LIMIT 5];
    n = 1;
  }
}
