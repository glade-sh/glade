public class HbN47 {
  static void a(Integer n) {
    List<SObject> rows = [SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole WHERE (Role = 'a' OR Role = 'b') LIMIT 1)];
    Integer zz = 'x';
  }
}
