public class HeR11 {
  static List<Contact> a(Integer n, Boolean b) {
    try { return [SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1) LIMIT 5]; } catch (Exception e) { n = 1; }
    n = 2;
    return null;
  }
}
