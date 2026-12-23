public class HbN45 {
  static void a(Integer n) {
    if ([SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1)].size() > 0) { n = 2; }
    Integer zz = 'x';
  }
}
