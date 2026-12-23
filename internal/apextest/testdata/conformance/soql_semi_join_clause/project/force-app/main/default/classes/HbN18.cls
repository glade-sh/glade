public class HbN18 {
  static void a(Integer n) {
    List<Contact> rows; rows = [SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1)];
    Integer zz = 'x';
  }
}
