public class HbN13 {
  static void a(Integer n) {
    for (Account c : [SELECT Id, (SELECT Id FROM Contacts WHERE Id IN (SELECT ContactId FROM OpportunityContactRole LIMIT 1)) FROM Account]) { n = 2; }
    Integer zz = 'x';
  }
}
