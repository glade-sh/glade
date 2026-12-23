public class Nc087 {
  public static void m() {
    Boolean q; List<Contact> l = [SELECT Id FROM Contact WHERE Birthdate = :q];
  }
}
