public class Qt04 {
  public static void m() {
    List<SObject> l = [SELECT Id FROM Opportunity WHERE Id IN (SELECT OpportunityId FROM Quote)];
  }
}
