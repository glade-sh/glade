public class HdN45 {
  static void take(List<Contact> c, Integer i) {}
  static void a(Integer n, String s, Set<Id> k) {
    Map<Id, Contact> c = new Map<Id, Contact>([SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1) LIMIT 5]);
    Integer zz = 'x';
  }
}
