public class HbN39 {
  static void a(Integer n) {
    List<SObject> rows = [SELECT Id, (SELECT Id FROM Contacts WHERE Name = 'a' AND Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1)) FROM Account];
    Integer zz = 'x';
  }
}
