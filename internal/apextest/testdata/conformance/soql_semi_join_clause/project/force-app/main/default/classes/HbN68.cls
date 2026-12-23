public class HbN68 {
  static void a(Integer n) {
    List<SObject> rows = [SELECT Id, (SELECT Id FROM Contacts WHERE Id IN (SELECT ContactId FROM OpportunityContactRole FOR UPDATE)) FROM Account LIMIT 5];
    Integer zz = 'x';
  }
}
