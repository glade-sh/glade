public class HcQ30 {
  static void a(Integer n) {
    List<SObject> rows = [SELECT Id, (SELECT Id FROM Contacts WHERE Id IN (SELECT ContactId FROM OpportunityContactRole GROUP BY ContactId HAVING COUNT(Id) > 1)) FROM Account];
    Integer zz = 'x';
  }
}
