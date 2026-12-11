String r;
Schema.SObjectField f=Schema.SObjectType.Contact.fields.getMap().get('gladens004__UngrantedNote__c');
if(f==null){r='absent';}else{Schema.DescribeFieldResult d=f.getDescribe();r='acc:'+d.isAccessible()+':cre:'+d.isCreateable()+':upd:'+d.isUpdateable()+':type:'+d.getType()+':len:'+d.getLength();}
System.debug('OBS|'+r);
