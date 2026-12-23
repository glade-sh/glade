public class HbN56 {
  static void a(Integer n) {
    List<SObject> rows = [SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole order by Id)];
    Integer zz = 'x';
  }
}
