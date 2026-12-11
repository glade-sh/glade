String r;
Map<String,Schema.RecordTypeInfo> m=Schema.SObjectType.gladens004__GladeRtObj__c.getRecordTypeInfosByDeveloperName();
List<String> k=new List<String>(m.keySet()); k.sort();
List<String> o=new List<String>();
for(String n:k){Schema.RecordTypeInfo i=m.get(n);o.add(n+'=avail:'+i.isAvailable()+':def:'+i.isDefaultRecordTypeMapping());}
r=String.join(o,',');
System.debug('OBS|'+r);
