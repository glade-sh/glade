public class HbN22 {
  static void a(Integer n) {
    List<SObject> rows = [SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1) OR Name = 'a'];
    Integer zz = 'x';
  }
}
