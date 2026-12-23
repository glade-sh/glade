public class HbN46 {
  static void a(Integer n) {
    Set<Id> k = new Map<Id, Contact>([SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1)]).keySet();
    Integer zz = 'x';
  }
}
