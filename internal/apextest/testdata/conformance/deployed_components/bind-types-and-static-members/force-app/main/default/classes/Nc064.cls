public class Nc064 {
  public static void m() {
    Decimal q; List<Contact> l = [SELECT Id FROM Contact WHERE AccountId = :q];
  }
}
