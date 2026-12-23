public class HeP01 {
  public List<Contact> p {
    get { return [SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1) LIMIT 5]; }
    set;
  }
}
