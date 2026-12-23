public class MvBad {
  static void assign(MvKid__c k, MvPar__c p, Contact c) {
    k.Par__r.No__c = 'y';
    p.Acc__r.No__c = 'y';
    p.Self__r.No__c = 'y';
    k.Par__r.Acc__r.No__c = 'y';
    k.Par__r.Na__c = null;
    k.Par__r.No__c += 'y';
    c.Account.No__c = 'y';
    for (MvKid__c each : new List<MvKid__c>{ k }) { each.Par__r.No__c = 'z'; }
  }
  static void activity() {
    List<Task> a = [SELECT Id FROM Task WHERE No__c != null];
    List<Event> b = [SELECT Id FROM Event ORDER BY No__c];
    List<Task> d = [SELECT toLabel(No__c) FROM Task];
    Integer n = [SELECT COUNT() FROM Task WHERE No__c = 'x'];
    List<List<SObject>> f = [FIND 'acme' RETURNING Task(No__c)];
  }
  static void location() {
    List<MvPar__c> a = [SELECT Id, No__Latitude__s FROM MvPar__c];
    List<MvPar__c> b = [SELECT Id FROM MvPar__c WHERE No__Longitude__s > 1];
    List<Account> c = [SELECT Id FROM Account ORDER BY No__Latitude__s];
    List<Contact> d = [SELECT Account.No__Latitude__s FROM Contact];
    List<List<SObject>> e = [FIND 'acme' RETURNING MvPar__c(Id, No__Latitude__s)];
  }
}
