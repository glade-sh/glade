public class HbN43 {
  static void a(Integer n) {
    List<SObject> rows = [SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1 FOR UPDATE)];
    Integer zz = 'x';
  }
}
