Boolean ok = true; String err = '';
try { List<Account> l = new List<Account>(); for (Integer i=0;i<3;i++) { l.add(new Account(Name='RA')); } insert l; } catch (Exception e) { ok = false; err = e.getTypeName() + ':' + e.getMessage(); if (err.length() > 160) { err = err.substring(0,160); } }

Map<String,Integer> m = new Map<String,Integer>();
for (LG__c l : [SELECT Tag__c FROM LG__c]) m.put(l.Tag__c, (m.containsKey(l.Tag__c) ? m.get(l.Tag__c) : 0) + 1);
List<String> keys = new List<String>(m.keySet()); keys.sort();
String s = ''; for (String k : keys) s += k + '=' + m.get(k) + ',';
System.debug('T042B|trig_bulk|ok=' + ok + '|err=' + err + '|logs=' + s);
