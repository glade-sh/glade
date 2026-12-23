public class Pd04 {
  void m(List<Contact> cs, List<Account> l) {
    Boolean x; for (Account a : l) while (x) { x = false; } x = [SELECT count() FROM Contact WHERE AccountId = :a.Id] > 0;
  }
}
