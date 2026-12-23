public class HeR20 {
  static List<Contact> a(Integer n, Boolean b) {
    return [SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1) LIMIT 5];
  }
}
