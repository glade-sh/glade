public class HbN48 {
  static void a(Integer n) {
    List<SObject> r1 = [SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1)];
    List<SObject> r2 = [SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1) LIMIT 5];
    Integer zz = 'x';
  }
}
