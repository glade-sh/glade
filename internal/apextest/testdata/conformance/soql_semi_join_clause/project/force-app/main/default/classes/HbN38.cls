public class HbN38 {
  static void a(Integer n) {
    List<SObject> rows = [SELECT Id, (SELECT Id FROM Contacts WHERE Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1) AND Name = 'a') FROM Account];
    Integer zz = 'x';
  }
}
