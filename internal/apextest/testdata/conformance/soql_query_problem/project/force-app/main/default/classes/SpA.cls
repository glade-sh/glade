public class SpA {
  static void go() {
    List<List<SObject>> l;
    l = [FIND 'a' RETURNING Contact(Account.Nope__c)];
    l = [FIND 'a' RETURNING Contact(Id, Account.Owner.Nope__c, Nada__c), Account(Nix__c)];
  }
}
