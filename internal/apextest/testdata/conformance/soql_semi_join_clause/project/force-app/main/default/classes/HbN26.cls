public class HbN26 {
  static void a(Integer n) {
    List<SObject> rows = [SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1) GROUP BY Id];
    Integer zz = 'x';
  }
}
