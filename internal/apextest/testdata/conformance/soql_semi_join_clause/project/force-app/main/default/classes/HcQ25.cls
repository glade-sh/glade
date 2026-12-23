public class HcQ25 {
  static void a(Integer n) {
    List<SObject> rows = [SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole WHERE Id != null LIMIT 1)];
    Integer zz = 'x';
  }
}
