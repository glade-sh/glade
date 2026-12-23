public class HcQ06 {
  static void a(Integer n) {
    List<SObject> rows = [SELECT Id, (SELECT Id FROM Contacts WHERE Id IN (SELECT ContactId FROM OpportunityContactRole GROUP BY ContactId)) FROM Account];
    Integer zz = 'x';
  }
}
