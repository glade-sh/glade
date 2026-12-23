public class HbN50 {
  static void a(Integer n) {
    List<SObject> rows = [SELECT Id, Nope__c FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1) LIMIT 5];
    Integer zz = 'x';
  }
}
