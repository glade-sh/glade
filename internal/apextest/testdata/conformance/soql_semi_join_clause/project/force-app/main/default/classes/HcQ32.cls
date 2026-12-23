public class HcQ32 {
  static void a(Integer n) {
    List<SObject> rows = [SELECT Id FROM Contact WHERE Name = 'a' AND Id IN (SELECT ContactId FROM OpportunityContactRole GROUP BY ContactId HAVING COUNT(Id) > 1) LIMIT 5];
    Integer zz = 'x';
  }
}
