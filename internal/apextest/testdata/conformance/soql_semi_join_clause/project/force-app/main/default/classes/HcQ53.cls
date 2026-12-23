public class HcQ53 {
  static void a(Integer n) {
    List<SObject> rows = [SELECT Id FROM Contact WHERE Id NOT IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1)];
    Integer zz = 'x';
  }
}
