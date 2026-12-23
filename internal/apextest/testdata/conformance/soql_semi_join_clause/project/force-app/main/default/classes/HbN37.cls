public class HbN37 {
  static void a(Integer n) {
    List<SObject> rows = [SELECT Id, (SELECT Id FROM Contacts WHERE Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1)) FROM Account ORDER BY Name];
    Integer zz = 'x';
  }
}
