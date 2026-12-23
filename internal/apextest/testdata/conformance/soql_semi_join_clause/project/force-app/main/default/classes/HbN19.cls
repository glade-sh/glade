public class HbN19 {
  static void a(Integer n) {
    List<Contact> rows; rows = [SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1) LIMIT 5];
    Integer zz = 'x';
  }
}
