public class Qn04 {
  public class Quote { }
  public static void m() {
    List<SObject> l = [SELECT Id FROM Opportunity WHERE Id IN (SELECT OpportunityId FROM Quote)];
  }
}
