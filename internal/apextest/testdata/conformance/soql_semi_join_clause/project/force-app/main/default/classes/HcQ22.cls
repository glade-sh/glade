public class HcQ22 {
  static void a(Integer n) {
    List<SObject> rows = [SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole WITH USER_MODE)];
    Integer zz = 'x';
  }
}
