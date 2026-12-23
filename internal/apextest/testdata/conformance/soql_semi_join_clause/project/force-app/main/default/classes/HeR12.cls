public class HeR12 {
  static List<Contact> a(Integer n, Boolean b) {
    try { return [SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1) LIMIT 5]; } finally { n = 1; }
    n = 2;
    return null;
  }
}
