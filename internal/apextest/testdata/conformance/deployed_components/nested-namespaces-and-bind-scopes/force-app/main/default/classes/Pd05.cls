public class Pd05 {
  void m(List<Contact> cs, List<Account> l) {
    Boolean x; for (Account a : l) do { x = false; } while (x); x = [SELECT count() FROM Contact WHERE AccountId = :a.Id] > 0;
  }
}
