public class HbN02 {
  static void a(Integer n) {
    List<SObject> rows = [SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1) AND AccountId IN (SELECT AccountId FROM Opportunity)];
    Integer zz = 'x';
  }
}
