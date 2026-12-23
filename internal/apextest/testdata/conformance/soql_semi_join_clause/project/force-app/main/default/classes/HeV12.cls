public class HeV12 {
  static void a(Integer n, Boolean b) {
    if ([SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1)].isEmpty()) return;
    n = 1;
  }
}
