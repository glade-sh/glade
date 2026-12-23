public class Qs11 {
  public static void m() {
    List<SObject> l = [SELECT Id, (SELECT Id FROM Quotes) FROM Opportunity];
  }
}
