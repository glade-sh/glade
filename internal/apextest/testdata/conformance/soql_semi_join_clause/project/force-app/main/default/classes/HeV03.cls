public class HeV03 {
  static void a(Integer n, Boolean b) {
    Object o = new List<Object>{[SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1)], [SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1)]};
  }
}
