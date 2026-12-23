public class HbN55 {
  static void a(Integer n) {
    List<SObject> rows = [SELECT Id FROM Contact WHERE Id NOT IN (SELECT ContactId FROM OpportunityContactRole GROUP BY ContactId)];
    Integer zz = 'x';
  }
}
