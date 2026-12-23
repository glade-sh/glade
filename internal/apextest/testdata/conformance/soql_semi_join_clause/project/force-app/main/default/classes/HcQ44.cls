public class HcQ44 {
  static void a(Integer n) {
    List<SObject> rows = [SELECT Id FROM Contact WHERE Name = 'a' AND Id IN (SELECT ContactId FROM OpportunityContactRole FOR VIEW) LIMIT 5];
    Integer zz = 'x';
  }
}
