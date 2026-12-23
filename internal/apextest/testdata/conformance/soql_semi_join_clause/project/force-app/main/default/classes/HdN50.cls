public class HdN50 {
  static void take(List<Contact> c, Integer i) {}
  static void a(Integer n, String s, Set<Id> k) {
    List<Contact> c = n > 1 ? [SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1) LIMIT 5] : null;
    Integer zz = 'x';
  }
}
