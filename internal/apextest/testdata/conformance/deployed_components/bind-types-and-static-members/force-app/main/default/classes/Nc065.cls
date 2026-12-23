public class Nc065 {
  public static void m() {
    Decimal q; List<Contact> l = [SELECT Id FROM Contact WHERE Birthdate = :q];
  }
}
