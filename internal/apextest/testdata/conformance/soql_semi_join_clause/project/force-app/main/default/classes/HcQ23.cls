public class HcQ23 {
  static void a(Integer n) {
    List<SObject> rows = [SELECT Id FROM Contact WHERE Name = 'a' AND Id IN (SELECT ContactId FROM OpportunityContactRole WITH USER_MODE) LIMIT 5];
    Integer zz = 'x';
  }
}
