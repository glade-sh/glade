public class HdN56 {
  static void take(List<Contact> c, Integer i) {}
  static void a(Integer n, String s, Set<Id> k) {
    System.debug([SELECT Id, (SELECT Id FROM Contacts WHERE Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1) LIMIT 2) FROM Account]);
    Integer zz = 'x';
  }
}
