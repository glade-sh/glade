public class HeV05 {
  static void a(Integer n, Boolean b) {
    List<Contact> x = b ? [SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1)] : [SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1)];
  }
}
