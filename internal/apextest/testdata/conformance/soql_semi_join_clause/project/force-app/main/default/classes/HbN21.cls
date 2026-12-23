public class HbN21 {
  static void a(Integer n) {
    List<SObject> rows = [SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1) AND AccountId = null AND Name = 'a'];
    Integer zz = 'x';
  }
}
