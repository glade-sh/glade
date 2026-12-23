public class HeR06 {
  static List<Contact> a(Integer n, Boolean b) {
    for (Integer i : new List<Integer>{1}) return [SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1) LIMIT 5];
    n = 2;
    return null;
  }
}
