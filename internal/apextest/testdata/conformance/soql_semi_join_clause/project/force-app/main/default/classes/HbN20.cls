public class HbN20 {
  static void a(Integer n) {
    List<SObject> rows = [SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1) AND Name = 'a'];
    Integer zz = 'x';
  }
}
