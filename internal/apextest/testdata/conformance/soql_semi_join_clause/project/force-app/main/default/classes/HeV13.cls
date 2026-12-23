public class HeV13 {
  static void a(Integer n, Boolean b) {
    for (Contact c : [SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1) LIMIT 5]) n = 1;
    n = 2;
  }
}
