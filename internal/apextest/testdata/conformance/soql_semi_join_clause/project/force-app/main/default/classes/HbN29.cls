public class HbN29 {
  static void a(Integer n) {
    List<SObject> rows = [SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1) WITH USER_MODE];
    Integer zz = 'x';
  }
}
