public class HdN02 {
  static void take(List<Contact> c, Integer i) {}
  static void a(Integer n, String s, Set<Id> k) {
    List<SObject> rows = [SELECT Id, (SELECT Id FROM Contacts WHERE Id IN (SELECT ContactId FROM OpportunityContactRole FOR UPDATE)) FROM Account WHERE Name = 'a'];
    Integer zz = 'x';
  }
}
