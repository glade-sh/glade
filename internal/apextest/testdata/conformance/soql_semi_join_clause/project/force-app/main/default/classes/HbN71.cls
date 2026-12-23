public class HbN71 {
  static void a(Integer n) {
    List<SObject> rows = [SELECT Name, COUNT(Id) FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1) GROUP BY Name];
    Integer zz = 'x';
  }
}
