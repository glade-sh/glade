public class HbN72 {
  static void a(Integer n) {
    List<SObject> rows = [SELECT Name, COUNT(Id) FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole GROUP BY Name)];
    Integer zz = 'x';
  }
}
