public class Pd06 {
  void m(List<Contact> cs, List<Account> l) {
    Boolean x; for (Account a : l) try { x = false; } catch (Exception e) { x = true; } finally { x = [SELECT count() FROM Contact WHERE AccountId = :a.Id] > 0; }
  }
}
