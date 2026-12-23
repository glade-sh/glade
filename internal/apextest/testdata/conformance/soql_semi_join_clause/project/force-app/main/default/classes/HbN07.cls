public class HbN07 {
  static void a(Integer n) {
    List<SObject> rows = [
      SELECT Id, (SELECT Id /* LIMIT 9 */ FROM Contacts WHERE Id IN (SELECT ContactId // LIMIT 3)
        FROM OpportunityContactRole /* ) */ LIMIT /* x */ 1 /* y */ ) /* z */ )
      FROM Account
    ];
    Integer zz = 'x';
  }
}
