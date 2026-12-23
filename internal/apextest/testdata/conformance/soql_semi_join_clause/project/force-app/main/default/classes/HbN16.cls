public class HbN16 {
  static void a(Integer n) {
    Integer k = [SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1)].size();
    Integer zz = 'x';
  }
}
