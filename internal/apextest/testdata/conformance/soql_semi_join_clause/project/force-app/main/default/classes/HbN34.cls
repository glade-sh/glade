public class HbN34 {
  static void a(Integer n) {
    List<SObject> rows = [SELECT Id, (SELECT Id FROM Opportunities), (SELECT Id FROM Contacts WHERE Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1)) FROM Account];
    Integer zz = 'x';
  }
}
