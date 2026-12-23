public class HcQ07 {
  static void a(Integer n) {
    List<SObject> rows = [SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole GROUP BY ContactId)];
    Integer zz = 'x';
  }
}
