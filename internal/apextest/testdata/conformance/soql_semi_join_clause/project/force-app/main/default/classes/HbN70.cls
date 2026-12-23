public class HbN70 {
  static void a(Integer n) {
    List<SObject> rows = [SELECT Id, (SELECT Id FROM Contacts WHERE (Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1))) FROM Account LIMIT 5];
    Integer zz = 'x';
  }
}
