public class HcQ18 {
  static void a(Integer n) {
    List<SObject> rows = [SELECT Id, (SELECT Id FROM Contacts WHERE Id IN (SELECT ContactId FROM OpportunityContactRole WITH SECURITY_ENFORCED)) FROM Account];
    Integer zz = 'x';
  }
}
