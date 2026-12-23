public class Nc053 {
  public static void m() {
    Id q; List<Contact> l = [SELECT Id FROM Contact WHERE AccountId = :q];
  }
}
