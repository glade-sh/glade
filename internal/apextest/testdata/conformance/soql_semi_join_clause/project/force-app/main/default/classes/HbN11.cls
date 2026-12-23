public class HbN11 {
  static void a(Integer n) {
    for (Contact c : [SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1)]) { n = 2; }
    Integer zz = 'x';
  }
}
