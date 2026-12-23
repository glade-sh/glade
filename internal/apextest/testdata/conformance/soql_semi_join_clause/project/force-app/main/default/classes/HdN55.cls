public class HdN55 {
  static void take(List<Contact> c, Integer i) {}
  static void a(Integer n, String s, Set<Id> k) {
    for (Account c : [SELECT Id, (SELECT Id FROM Contacts WHERE Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1) LIMIT 2) FROM Account]) { n = 2; }
    Integer zz = 'x';
  }
}
