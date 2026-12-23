public class HbN05 {
  static void a(Integer n) {
    List<SObject> rows = [SELECT Id, (SELECT Id FROM Contacts WHERE Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1) AND AccountId IN (SELECT AccountId FROM Opportunity)) FROM Account];
    Integer zz = 'x';
  }
}
