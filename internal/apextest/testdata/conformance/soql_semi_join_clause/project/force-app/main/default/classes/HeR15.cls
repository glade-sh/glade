public class HeR15 {
  static List<Contact> a(Integer n, Boolean b) {
    do { return [SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1) LIMIT 5]; } while (b);
    n = 2;
    return null;
  }
}
