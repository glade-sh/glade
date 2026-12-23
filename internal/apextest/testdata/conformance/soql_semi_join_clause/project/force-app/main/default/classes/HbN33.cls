public class HbN33 {
  static void a(Integer n) {
    List<SObject> rows = [SELECT Id, (SELECT Id FROM Contacts WHERE Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1)), (SELECT Id FROM Opportunities) FROM Account];
    Integer zz = 'x';
  }
}
