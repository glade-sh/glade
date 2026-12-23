public class HeP00 {
  public List<Contact> p {
    get { return [SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1)]; }
    set;
  }
}
