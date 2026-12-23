public class HbN42 {
  static void a(Integer n) {
    List<SObject> rows = [SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole FOR REFERENCE)];
    Integer zz = 'x';
  }
}
