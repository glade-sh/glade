public class HbN14 {
  static void a(Integer n) {
    System.debug([SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1)]);
    Integer zz = 'x';
  }
}
