public class HcQ21 {
  static void a(Integer n) {
    List<SObject> rows = [SELECT Id, (SELECT Id FROM Contacts WHERE Id IN (SELECT ContactId FROM OpportunityContactRole WITH USER_MODE)) FROM Account];
    Integer zz = 'x';
  }
}
