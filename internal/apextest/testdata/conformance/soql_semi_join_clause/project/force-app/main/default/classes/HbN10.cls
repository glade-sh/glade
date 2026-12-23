public class HbN10 {
  static void a(Integer n) {
    List<SObject> rows = [SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole WHERE Role = :String.valueOf(n) LIMIT :(n + 1))];
    Integer zz = 'x';
  }
}
