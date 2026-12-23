public class Nc054 {
  public static void m() {
    Id q; List<Contact> l = [SELECT Id FROM Contact WHERE Birthdate = :q];
  }
}
