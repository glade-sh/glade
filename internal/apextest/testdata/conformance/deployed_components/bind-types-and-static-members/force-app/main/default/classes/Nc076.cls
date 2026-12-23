public class Nc076 {
  public static void m() {
    Date q; List<Contact> l = [SELECT Id FROM Contact WHERE Birthdate = :q];
  }
}
