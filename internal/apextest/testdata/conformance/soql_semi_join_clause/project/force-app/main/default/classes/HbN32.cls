public class HbN32 {
  static void a(Integer n) {
    List<SObject> rows = [SELECT Id, (SELECT Id FROM Contacts WHERE Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1) ORDER BY Id) FROM Account];
    Integer zz = 'x';
  }
}
