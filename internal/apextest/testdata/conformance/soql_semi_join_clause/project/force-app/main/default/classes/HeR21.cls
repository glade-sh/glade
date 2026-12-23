public class HeR21 {
  static List<Contact> a(Integer n, Boolean b) {
    if (n > 0) { return [SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1)]; } else { return null; }
  }
}
