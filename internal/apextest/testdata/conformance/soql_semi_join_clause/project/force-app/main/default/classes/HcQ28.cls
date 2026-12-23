public class HcQ28 {
  static void a(Integer n) {
    List<SObject> rows = [SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole WHERE Id != null ORDER BY Id LIMIT 1)];
    Integer zz = 'x';
  }
}
