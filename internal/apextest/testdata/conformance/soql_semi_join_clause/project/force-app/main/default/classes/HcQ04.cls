public class HcQ04 {
  static void a(Integer n) {
    List<SObject> rows = [SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole ORDER BY Id)];
    Integer zz = 'x';
  }
}
