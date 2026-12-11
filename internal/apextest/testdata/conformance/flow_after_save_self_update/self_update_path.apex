Boolean ok = true; String err = '';
try { Account b = new Account(Name='RX'); insert b; b.Name='RA'; update b;  } catch (Exception e) { ok = false; err = e.getTypeName() + ':' + e.getMessage(); if (err.length() > 160) { err = err.substring(0,160); } }

Map<String,Integer> m = new Map<String,Integer>();
for (LG__c l : [SELECT Tag__c FROM LG__c]) m.put(l.Tag__c, (m.containsKey(l.Tag__c) ? m.get(l.Tag__c) : 0) + 1);
List<String> keys = new List<String>(m.keySet()); keys.sort();
String s = ''; for (String k : keys) s += k + '=' + m.get(k) + ',';
List<Account> al = [SELECT Note__c, Hits__c FROM Account WHERE Name = 'RA' LIMIT 1]; Account a = al.isEmpty() ? new Account(Name='none', Note__c='none') : al[0]; Integer n = al.size();
System.debug('T042|self_update_path|ok=' + ok + '|err=' + err + '|logs=' + s + '|rows=' + n + '|note=' + a.Note__c + '|hits=' + a.Hits__c);
