public class HbN53 {
  static void a(Integer n) {
    List<SObject> rows = [SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT :zq) LIMIT 5];
    Integer zz = 'x';
  }
}
