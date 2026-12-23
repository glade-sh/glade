public class Qn11 {
  public class Quote { }
  public static void m() {
    List<SObject> l = [SELECT Id, (SELECT Id FROM Quotes) FROM Opportunity];
  }
}
