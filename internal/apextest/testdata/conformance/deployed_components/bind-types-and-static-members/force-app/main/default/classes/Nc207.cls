public class Nc207 {
  public static void m() {
    Long q; List<Contact> l = [SELECT Id FROM Contact WHERE AccountId = :q];
  }
}
