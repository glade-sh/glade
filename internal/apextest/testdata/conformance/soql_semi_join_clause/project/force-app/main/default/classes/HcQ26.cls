public class HcQ26 {
  static void a(Integer n) {
    List<SObject> rows = [SELECT Id FROM Contact WHERE Name = 'a' AND Id IN (SELECT ContactId FROM OpportunityContactRole WHERE Id != null LIMIT 1) LIMIT 5];
    Integer zz = 'x';
  }
}
