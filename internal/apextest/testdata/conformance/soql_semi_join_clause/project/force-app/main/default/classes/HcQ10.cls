public class HcQ10 {
  static void a(Integer n) {
    List<SObject> rows = [SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole OFFSET 1)];
    Integer zz = 'x';
  }
}
