public class HdN62 {
  static void take(List<Contact> c, Integer i) {}
  static void a(Integer n, String s, Set<Id> k) {
    return;
  }
  static List<Account> b() {
    return [SELECT Id, (SELECT Id FROM Contacts WHERE Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1)) FROM Account];
  }
  static void d() {
    Integer zz = 'x';
  }
}
