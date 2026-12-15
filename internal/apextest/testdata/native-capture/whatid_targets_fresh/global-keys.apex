Map<String,Schema.SObjectType> g=Schema.getGlobalDescribe();
Map<String,String> p=new Map<String,String>();
Integer parts=0;
for(String k : g.keySet()) {
  p.put(k,String.valueOf(g.get(k)));
  if(p.size()==16) { System.debug('INVN|'+parts+'|'+JSON.serialize(p)); parts++; p.clear(); }
}
if(!p.isEmpty()) {System.debug('INVN|'+parts+'|'+JSON.serialize(p)); parts++;}
Organization o=[SELECT OrganizationType FROM Organization];
System.debug('INVEND|'+parts+'|'+g.size()+'|'+o.OrganizationType);
