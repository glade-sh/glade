public class HbN69 {
  static void a(Integer n) {
    List<SObject> rows = [SELECT Id, (SELECT Id FROM Contacts WHERE Id IN (SELECT ContactId FROM OpportunityContactRole ALL ROWS)) FROM Account LIMIT 5];
    Integer zz = 'x';
  }
}
