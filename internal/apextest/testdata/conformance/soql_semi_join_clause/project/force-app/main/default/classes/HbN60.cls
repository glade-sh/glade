public class HbN60 {
  static void a(Integer n) {
    return;
  }
  static List<Contact> f = [SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1) LIMIT 5];
  static void b() {
    Integer zz = 'x';
  }
}
