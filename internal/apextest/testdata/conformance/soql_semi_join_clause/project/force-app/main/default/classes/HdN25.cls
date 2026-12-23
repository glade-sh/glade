public class HdN25 {
  static void take(List<Contact> c, Integer i) {}
  static void a(Integer n, String s, Set<Id> k) {
    List<SObject> rows = [SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1) GROUP BY Name HAVING COUNT(Id) > 1];
    Integer zz = 'x';
  }
}
