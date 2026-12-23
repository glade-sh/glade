public class HcQ09 {
  static void a(Integer n) {
    List<SObject> rows = [SELECT Id, (SELECT Id FROM Contacts WHERE Id IN (SELECT ContactId FROM OpportunityContactRole OFFSET 1)) FROM Account];
    Integer zz = 'x';
  }
}
