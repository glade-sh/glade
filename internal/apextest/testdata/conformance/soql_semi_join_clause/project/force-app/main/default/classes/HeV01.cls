public class HeV01 {
  static void a(Integer n, Boolean b) {
    System.assertEquals([SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1) LIMIT 5], [SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1)]);
  }
}
