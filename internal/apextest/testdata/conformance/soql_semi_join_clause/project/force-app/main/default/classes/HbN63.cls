public class HbN63 {
  static void a(Integer n) {
    List<SObject> rows = [SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1) AND Id NOT IN (SELECT ContactId FROM OpportunityContactRole)];
    Integer zz = 'x';
  }
}
