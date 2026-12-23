public class HbN23 {
  static void a(Integer n) {
    List<SObject> rows = [SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1) ORDER BY Id];
    Integer zz = 'x';
  }
}
