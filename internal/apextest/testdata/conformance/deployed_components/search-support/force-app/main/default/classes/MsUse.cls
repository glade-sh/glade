public class MsUse {
  static void run() {
    List<List<SObject>> a = [FIND 'acme' RETURNING MsOn__c(Id, T__c, Loc__Latitude__s)];
    List<List<SObject>> b = [FIND 'acme' RETURNING MsOn__c(Id, No__c)];
    List<List<SObject>> c = [FIND 'acme' RETURNING MsOn__c];
    List<List<SObject>> d = [FIND 'acme' RETURNING MsOff__c];
    List<List<SObject>> e = [FIND 'acme' RETURNING MsOff__c(Id)];
    List<List<SObject>> f = [FIND 'acme' RETURNING Account(Id), MsOff__c(Id)];
    List<List<SObject>> g = [FIND 'acme' RETURNING Account(No__c), MsOff__c(Id)];
    List<List<SObject>> h = [FIND 'acme' RETURNING MsOff__c(Id), Account(No__c)];
    List<List<SObject>> i = [FIND 'acme' RETURNING MsOff__c(Id), MsNone__c(Id)];
    List<List<SObject>> j = [FIND 'acme' RETURNING MsNone__c(Id), MsOff__c(Id)];
  }
}
