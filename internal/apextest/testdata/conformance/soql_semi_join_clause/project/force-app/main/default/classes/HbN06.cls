public class HbN06 {
  static void a(Integer n) {
    List<SObject> rows = [
      SELECT Id
      FROM Contact
      WHERE Id IN (
        SELECT ContactId
        FROM OpportunityContactRole
        ORDER BY Id
        LIMIT 1
      )
    ];
    Integer zz = 'x';
  }
}
