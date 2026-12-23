public class HdN01 {
  static void take(List<Contact> c, Integer i) {}
  static void a(Integer n, String s, Set<Id> k) {
    List<SObject> rows = [SELECT Id, (SELECT Id FROM Contacts WHERE (Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1))) FROM Account ORDER BY Name];
    Integer zz = 'x';
  }
}
