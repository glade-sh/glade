public class HcQ24 {
  static void a(Integer n) {
    List<SObject> rows = [SELECT Id, (SELECT Id FROM Contacts WHERE Id IN (SELECT ContactId FROM OpportunityContactRole WHERE Id != null LIMIT 1)) FROM Account];
    Integer zz = 'x';
  }
}
