public class HcQ54 {
  static void a(Integer n) {
    List<SObject> rows = [SELECT Id, (SELECT Id FROM Contacts WHERE Id NOT IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1) LIMIT 2) FROM Account WHERE Name = 'a'];
    Integer zz = 'x';
  }
}
