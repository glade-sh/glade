public class HeV06 {
  static void a(Integer n, Boolean b) {
    List<Contact> x = [SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1)], y = [SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1)];
  }
}
