public class HbN57 {
  static void a(Integer n) {
    List<SObject> rows = [SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole ORDER BY ContactId)];
    Integer zz = 'x';
  }
}
