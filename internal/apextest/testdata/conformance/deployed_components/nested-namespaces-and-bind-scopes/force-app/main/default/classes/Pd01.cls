public class Pd01 {
  void m(List<Contact> cs, List<Account> l) {
    Map<Id, Id> ids; List<Account> a; for (Contact c : cs) if (c.AccountId == null) ids = new Map<Id, Id>{ c.Id => c.Id }; else a = [SELECT Id FROM Account WHERE Id = :c.AccountId];
  }
}
