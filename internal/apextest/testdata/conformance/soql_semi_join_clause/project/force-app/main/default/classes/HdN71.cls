public class HdN71 {
  static void take(List<Contact> c, Integer i) {}
  static void a(Integer n, String s, Set<Id> k) {
    List<SObject> rows = [SELECT TYPEOF What WHEN Account THEN Id ELSE Name END FROM Event WHERE WhoId IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1)];
    Integer zz = 'x';
  }
}
