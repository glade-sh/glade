public class HbN15 {
  static void a(Integer n) {
    System.debug([SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1) LIMIT 5]);
    Integer zz = 'x';
  }
}
