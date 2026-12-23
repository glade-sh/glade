public class HbN49 {
  static void a(Integer n) {
    List<SObject> rows = [SELECT Id, Nope__c FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1)];
    Integer zz = 'x';
  }
}
