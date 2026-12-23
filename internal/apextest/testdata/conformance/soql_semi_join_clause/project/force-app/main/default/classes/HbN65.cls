public class HbN65 {
  static void a(Integer n) {
    List<SObject> rows = [SELECT Id FROM Contact WHERE (Name = 'a' AND Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1))];
    Integer zz = 'x';
  }
}
