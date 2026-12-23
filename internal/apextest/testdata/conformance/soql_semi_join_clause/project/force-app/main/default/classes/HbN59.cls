public class HbN59 {
  static void a(Integer n) {
    return;
  }
  static List<Contact> f = [SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1)];
  static void b() {
    Integer zz = 'x';
  }
}
