public class HcQ37 {
  static void a(Integer n) {
    List<SObject> rows = [SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole limit 1)];
    Integer zz = 'x';
  }
}
