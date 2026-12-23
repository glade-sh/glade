public class HdN12 {
  static void take(List<Contact> c, Integer i) {}
  static void a(Integer n, String s, Set<Id> k) {
    List<SObject> rows = [SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1) AND CreatedDate > 2020-01-01T00:00:00Z];
    Integer zz = 'x';
  }
}
