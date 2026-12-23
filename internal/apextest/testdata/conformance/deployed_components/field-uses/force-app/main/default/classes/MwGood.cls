public class MwGood {
  static void reads(MvKid__c k, MvPar__c p, Contact c, Task tk, Event ev, Account ac) {
    Object a = k.Par__r.T__c;
    Object b = p.Acc__r.T__c;
    Object d = c.Account.T__c;
    Object e = tk.Act__c;
    Object f = ev.Act__c;
    Object g = p.Loc__Latitude__s;
    Object h = p.Loc__c;
    Object i = ac.Loc__Longitude__s;
    Object j = k.Par__r.Loc__Latitude__s;
  }
  static void assigns(MvKid__c k, MvPar__c p, Task tk, Event ev, Account ac) {
    tk.Act__c = 'x';
    ev.Act__c = 'x';
    p.Loc__Latitude__s = 1;
    ac.Loc__Longitude__s = 1;
    k.Par__r.Loc__Latitude__s = 1;
    Task a = new Task(Act__c = 'x');
    MvPar__c b = new MvPar__c(Loc__Latitude__s = 1);
  }
  static void tokens() {
    Schema.SObjectField a = Task.Act__c;
    Schema.SObjectField b = MvPar__c.Loc__Latitude__s;
    Schema.SObjectField d = MvPar__c.Loc__c;
  }
  static void selects() {
    List<Task> a = [SELECT Act__c FROM Task];
    List<Event> b = [SELECT Act__c FROM Event];
    List<MvPar__c> d = [SELECT Loc__c FROM MvPar__c];
    List<MvPar__c> e = [SELECT Acc__r.T__c FROM MvPar__c];
    List<MvKid__c> f = [SELECT Par__r.Loc__Latitude__s FROM MvKid__c];
    List<Contact> g = [SELECT Account.T__c FROM Contact];
    List<Account> h = [SELECT Id, (SELECT Act__c FROM Tasks) FROM Account];
  }
  static void filters() {
    List<MvPar__c> a = [SELECT Id FROM MvPar__c WHERE Acc__r.T__c = 'x'];
    List<MvKid__c> b = [SELECT Id FROM MvKid__c ORDER BY Par__r.T__c];
    List<MvKid__c> d = [SELECT Id FROM MvKid__c WHERE Par__r.Loc__Latitude__s > 1];
    List<MvPar__c> e = [SELECT Id FROM MvPar__c WHERE DISTANCE(Loc__c, GEOLOCATION(1, 2), 'mi') < 20];
    List<AggregateResult> f = [SELECT T__c FROM MvPar__c GROUP BY T__c];
  }
  static void searches() {
    List<List<SObject>> a = [FIND 'acme' RETURNING Account(Id, T__c)];
    List<List<SObject>> b = [FIND 'acme' RETURNING Event(Act__c)];
    List<List<SObject>> d = [FIND 'acme' RETURNING Account(Loc__Longitude__s)];
  }
}
