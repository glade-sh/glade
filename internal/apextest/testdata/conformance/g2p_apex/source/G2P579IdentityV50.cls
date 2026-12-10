@IsTest private class G2P579IdentityV50 { private static Id typed(Id value) { return value; }
@IsTest static void probe() {
Map<String,String> vals = new Map<String,String>();
String raw='a010é0000000001', expanded=raw+'AAA', shortInput='a010é000000001';
Object boxed=raw;
Id a=raw, b=expanded;
vals.put('assignment',String.valueOf(a)); vals.put('long',String.valueOf(b));
vals.put('cast',String.valueOf((Id)boxed)); vals.put('typed',String.valueOf(typed(raw)));
vals.put('value',String.valueOf(Id.valueOf(raw)));
try {Id bad=shortInput; vals.put('short',String.valueOf(bad));} catch(Exception e){vals.put('short',e.getTypeName()+'|'+e.getMessage());}
vals.put('eq',String.valueOf(a==b)); vals.put('equals',String.valueOf(a.equals(b)));
vals.put('hash',String.valueOf(a.hashCode())); vals.put('hashEq',String.valueOf(a.hashCode()==b.hashCode()));
Map<Id,String> byId=new Map<Id,String>{a=>'found'}; vals.put('map',byId.get(b));
Set<Id> ids=new Set<Id>{a}; vals.put('set',String.valueOf(ids.contains(b)));
try {vals.put('to15',a.to15());} catch(Exception e){vals.put('to15',e.getTypeName()+'|'+e.getMessage());}
System.assert(false,'G2P|'+JSON.serialize(vals));
} }
