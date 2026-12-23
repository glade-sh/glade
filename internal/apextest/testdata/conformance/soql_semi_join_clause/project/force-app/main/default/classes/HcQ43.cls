public class HcQ43 {
  static void a(Integer n) {
    List<SObject> rows = [SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole FOR VIEW)];
    Integer zz = 'x';
  }
}
