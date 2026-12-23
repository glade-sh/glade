public class Pd07 {
  void m(List<Contact> cs, List<Account> l) {
    for (Account a : l) System.runAs(new User()) { Integer x = [SELECT count() FROM Contact WHERE AccountId = :a.Id]; }
  }
}
