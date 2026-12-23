public class HcQ19 {
  static void a(Integer n) {
    List<SObject> rows = [SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole WITH SECURITY_ENFORCED)];
    Integer zz = 'x';
  }
}
