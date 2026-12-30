@IsTest public class NiKit {
  public static List<NiRow__c> rows; public static NiRow__c m, n, e;
  public static void init() { m = new NiRow__c(Name='m'); n = new NiRow__c(Name='n'); e = new NiRow__c(Name='e'); rows = new List<NiRow__c>{m, n, e}; }
  public static String names(Set<String> s) { List<String> o = new List<String>(); for (NiRow__c r : rows) if (s.contains(r.Name)) o.add(r.Name); return o.isEmpty() ? '-' : String.join(o, ' '); }
  public static String one(String fname, String el, Object vals, Boolean pass) {
    Map<String,Object> p = new Map<String,Object>(); if (pass) p.put('vals', vals); Savepoint sp = Database.setSavepoint(); String r;
    try { Flow.Interview i = Flow.Interview.createInterview(fname, p); i.start(); String err = (String) i.getVariableValue('err'); Set<String> s = new Set<String>();
      if (el == 'get') { List<SObject> l = (List<SObject>) i.getVariableValue('out'); if (l != null) for (SObject x : l) for (NiRow__c q : rows) if (q.Id == x.Id) s.add(q.Name); r = 'found ' + names(s); }
      else if (el == 'upd') { for (NiRow__c q : [SELECT Name FROM NiRow__c WHERE Hit__c = true]) s.add(q.Name); r = 'changed ' + names(s); }
      else { Set<String> left = new Set<String>(); for (NiRow__c q : [SELECT Name FROM NiRow__c]) left.add(q.Name); for (NiRow__c q : rows) if (!left.contains(q.Name)) s.add(q.Name); r = 'deleted ' + names(s); }
      if (err != null) r = 'fault {' + err + '} ; ' + r;
    } catch (Exception x) { r = 'threw ' + x.getTypeName() + ' {' + x.getMessage() + '}'; }
    Database.rollback(sp); return r; }
}
