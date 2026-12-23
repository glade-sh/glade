public class HbN17 {
  static void a(Integer n) {
    Contact k = [SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1)][0];
    Integer zz = 'x';
  }
}
