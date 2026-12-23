public class HeR05 {
  static List<Contact> a(Integer n, Boolean b) {
    for (Integer i = 0; i < 2; i++) return [SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1) LIMIT 5];
    n = 2;
    return null;
  }
}
