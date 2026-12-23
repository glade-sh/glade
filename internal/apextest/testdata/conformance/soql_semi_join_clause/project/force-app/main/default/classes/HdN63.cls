public class HdN63 {
  static void take(List<Contact> c, Integer i) {}
  static void a(Integer n, String s, Set<Id> k) {
    if (n > 1) {
      List<Contact> c = [SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1) LIMIT 5];
      n = 3;
    }
    Integer zz = 'x';
  }
}
