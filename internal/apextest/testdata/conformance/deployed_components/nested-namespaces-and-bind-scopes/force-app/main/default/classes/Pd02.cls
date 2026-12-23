public class Pd02 {
  void m(List<Contact> cs, List<Account> l) {
    Boolean x; for (Account a : l) do { x = false; } while ([SELECT count() FROM Contact WHERE AccountId = :a.Id] > 0);
  }
}
