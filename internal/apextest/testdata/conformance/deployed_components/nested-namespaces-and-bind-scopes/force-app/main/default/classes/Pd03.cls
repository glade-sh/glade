public class Pd03 {
  void m(List<Contact> cs, List<Account> l) {
    Boolean x; for (Account a : l) if (x) do { x = false; } while (x); else x = [SELECT count() FROM Contact WHERE AccountId = :a.Id] > 0;
  }
}
