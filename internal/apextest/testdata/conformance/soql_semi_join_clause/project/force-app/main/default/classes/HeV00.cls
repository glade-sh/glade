public class HeV00 {
  static void a(Integer n, Boolean b) {
    System.assertEquals([SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1)], [SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1)]);
  }
}
