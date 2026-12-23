public class MvGood {
  static void assign(MvKid__c k, MvPar__c p, Contact c) {
    k.Par__r.T__c = 'y';
    p.Acc__r.T__c = 'y';
    p.Self__r.T__c = 'y';
    k.Par__r.Acc__r.T__c = 'y';
    k.Par__r.Acc__c = null;
    k.Par__r.T__c += 'y';
    c.Account.T__c = 'y';
    for (MvKid__c each : new List<MvKid__c>{ k }) { each.Par__r.T__c = 'z'; }
  }
  static void activity() {
    List<Task> a = [SELECT Id FROM Task WHERE Act__c != null];
    List<Event> b = [SELECT Id FROM Event ORDER BY Act__c];
    List<Task> d = [SELECT toLabel(Act__c) FROM Task];
    Integer n = [SELECT COUNT() FROM Task WHERE Act__c = 'x'];
    List<List<SObject>> f = [FIND 'acme' RETURNING Task(Act__c)];
  }
  static void location() {
    List<MvPar__c> a = [SELECT Id, Loc__Latitude__s FROM MvPar__c];
    List<MvPar__c> b = [SELECT Id FROM MvPar__c WHERE Loc__Longitude__s > 1];
    List<Account> c = [SELECT Id FROM Account ORDER BY Loc__Latitude__s];
    List<Contact> d = [SELECT Account.Loc__Latitude__s FROM Contact];
    List<List<SObject>> e = [FIND 'acme' RETURNING MvPar__c(Id, Loc__Latitude__s)];
  }
}
