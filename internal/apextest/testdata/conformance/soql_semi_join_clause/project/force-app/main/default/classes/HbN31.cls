public class HbN31 {
  static void a(Integer n) {
    List<SObject> rows = [SELECT Id FROM Contact WHERE NOT (Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1))];
    Integer zz = 'x';
  }
}
