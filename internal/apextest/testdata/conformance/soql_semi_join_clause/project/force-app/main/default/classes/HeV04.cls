public class HeV04 {
  static void a(Integer n, Boolean b) {
    System.debug([SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1)]); System.debug([SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1)]);
  }
}
