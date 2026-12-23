public class HdN59 {
  static void take(List<Contact> c, Integer i) {}
  static void a(Integer n, String s, Set<Id> k) {
    System.debug([SELECT Id FROM Contact WHERE (Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1))]);
    Integer zz = 'x';
  }
}
