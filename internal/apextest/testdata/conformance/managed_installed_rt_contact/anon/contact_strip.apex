String r;
Contact c=new Contact(LastName='nsq',gladens004__UngrantedNote__c='v');
SObjectAccessDecision d=Security.stripInaccessible(AccessType.CREATABLE,new List<Contact>{c});
List<String> k=new List<String>(); for(String s:d.getRemovedFields().get('Contact')==null?new Set<String>():d.getRemovedFields().get('Contact')){k.add(s);} k.sort();
r='removed:'+String.join(k,',');
System.debug('OBS|'+r);
