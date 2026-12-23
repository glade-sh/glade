public class HcQ41 {
  static void a(Integer n) {
    List<SObject> rows = [SELECT Id FROM Contact WHERE Name = 'a' AND Id IN (SELECT ContactId FROM OpportunityContactRole ORDER BY Id LIMIT 1) LIMIT 5];
    Integer zz = 'x';
  }
}
