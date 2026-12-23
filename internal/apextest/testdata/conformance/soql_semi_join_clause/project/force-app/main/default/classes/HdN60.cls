public class HdN60 {
  static void take(List<Contact> c, Integer i) {}
  static void a(Integer n, String s, Set<Id> k) {
    for (Contact c : [SELECT Id FROM Contact WHERE (Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1))]) { n = 2; }
    Integer zz = 'x';
  }
}
