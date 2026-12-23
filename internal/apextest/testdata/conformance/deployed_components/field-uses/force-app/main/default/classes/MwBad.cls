public class MwBad {
  static void reads(MvKid__c k, MvPar__c p, Contact c, Task tk, Event ev, Account ac) {
    Object a = k.Par__r.No__c;
    Object b = p.Acc__r.No__c;
    Object d = c.Account.No__c;
    Object e = tk.No__c;
    Object f = ev.No__c;
    Object g = p.No__Latitude__s;
    Object h = p.No__c;
    Object i = ac.No__Longitude__s;
    Object j = k.Par__r.No__Latitude__s;
  }
  static void assigns(MvKid__c k, MvPar__c p, Task tk, Event ev, Account ac) {
    tk.No__c = 'x';
    ev.No__c = 'x';
    p.No__Latitude__s = 1;
    ac.No__Longitude__s = 1;
    k.Par__r.No__Latitude__s = 1;
    Task a = new Task(No__c = 'x');
    MvPar__c b = new MvPar__c(No__Latitude__s = 1);
  }
  static void tokens() {
    Schema.SObjectField a = Task.No__c;
    Schema.SObjectField b = MvPar__c.No__Latitude__s;
    Schema.SObjectField d = MvPar__c.No__c;
  }
  static void selects() {
    List<Task> a = [SELECT No__c FROM Task];
    List<Event> b = [SELECT No__c FROM Event];
    List<MvPar__c> d = [SELECT No__c FROM MvPar__c];
    List<MvPar__c> e = [SELECT Acc__r.No__c FROM MvPar__c];
    List<MvKid__c> f = [SELECT Par__r.No__Latitude__s FROM MvKid__c];
    List<Contact> g = [SELECT Account.No__c FROM Contact];
    List<Account> h = [SELECT Id, (SELECT No__c FROM Tasks) FROM Account];
  }
  static void filters() {
    List<MvPar__c> a = [SELECT Id FROM MvPar__c WHERE Acc__r.No__c = 'x'];
    List<MvKid__c> b = [SELECT Id FROM MvKid__c ORDER BY Par__r.No__c];
    List<MvKid__c> d = [SELECT Id FROM MvKid__c WHERE Par__r.No__Latitude__s > 1];

    List<AggregateResult> f = [SELECT No__c FROM MvPar__c GROUP BY No__c];
  }
  static void searches() {
    List<List<SObject>> a = [FIND 'acme' RETURNING Account(Id, No__c)];
    List<List<SObject>> b = [FIND 'acme' RETURNING Event(No__c)];
    List<List<SObject>> d = [FIND 'acme' RETURNING Account(No__Longitude__s)];
  }
}
