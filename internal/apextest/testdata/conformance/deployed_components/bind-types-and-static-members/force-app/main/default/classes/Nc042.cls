public class Nc042 {
  public static void m() {
    String q; List<Contact> l = [SELECT Id FROM Contact WHERE AccountId = :q];
  }
}
