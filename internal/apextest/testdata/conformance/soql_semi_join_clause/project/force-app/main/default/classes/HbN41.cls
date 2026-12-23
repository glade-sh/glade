public class HbN41 {
  static void a(Integer n) {
    List<SObject> rows = [SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole ORDER BY Id DESC NULLS LAST, CreatedDate)];
    Integer zz = 'x';
  }
}
