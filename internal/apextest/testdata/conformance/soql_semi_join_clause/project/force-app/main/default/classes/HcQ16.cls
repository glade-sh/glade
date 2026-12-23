public class HcQ16 {
  static void a(Integer n) {
    List<SObject> rows = [SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole ALL ROWS)];
    Integer zz = 'x';
  }
}
