public class HeV07 {
  static void a(Integer n, Boolean b) {
    List<Contact> x = [SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole WITH DATA CATEGORY Geo__c AT Usa__c)];
  }
}
