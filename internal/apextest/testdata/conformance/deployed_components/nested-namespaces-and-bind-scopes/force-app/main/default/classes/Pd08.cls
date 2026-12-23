public class Pd08 {
  void m(List<Contact> cs, List<Account> l) {
    Integer x; for (Account a : l) switch on a.Name { when 'x' { x = 1; } when else { x = [SELECT count() FROM Contact WHERE AccountId = :a.Id]; } }
  }
}
