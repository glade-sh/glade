public class HbN28 {
  static void a(Integer n) {
    List<SObject> rows = [SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1) OFFSET 2];
    Integer zz = 'x';
  }
}
