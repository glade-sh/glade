public class Pd00 {
  void m(List<Contact> cs, List<Account> l) {
    Set<Id> ids; List<Account> a; for (Contact c : cs) if (c.AccountId == null) ids = new Set<Id>{ c.Id }; else a = [SELECT Id FROM Account WHERE Id = :c.AccountId];
  }
}
