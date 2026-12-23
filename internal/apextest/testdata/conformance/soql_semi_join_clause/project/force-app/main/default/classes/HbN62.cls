public class HbN62 {
  static void a(Integer n) {
    return;
  }
  static List<Contact> b() {
    return [SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1) LIMIT 5];
  }
  static void d() {
    Integer zz = 'x';
  }
}
