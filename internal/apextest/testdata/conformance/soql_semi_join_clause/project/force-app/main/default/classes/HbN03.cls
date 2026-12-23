public class HbN03 {
  static void a(Integer n) {
    List<SObject> rows = [SELECT Id FROM Contact WHERE AccountId IN (SELECT AccountId FROM Opportunity) AND Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1)];
    Integer zz = 'x';
  }
}
