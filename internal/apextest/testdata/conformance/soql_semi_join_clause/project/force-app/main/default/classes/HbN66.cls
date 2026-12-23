public class HbN66 {
  static void a(Integer n) {
    List<SObject> rows = [SELECT Id FROM Contact WHERE (Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1)) LIMIT 5];
    Integer zz = 'x';
  }
}
