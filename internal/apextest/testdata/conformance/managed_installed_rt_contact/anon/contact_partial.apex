String r;
Contact c=new Contact(LastName='nsq',gladens004__UngrantedNote__c='v');
Database.SaveResult s=Database.insert(c,false);
List<String> o=new List<String>();
for(Database.Error e:s.getErrors()){o.add(String.valueOf(e.getStatusCode())+':'+e.getMessage()+':'+e.getFields());}
r='success:'+s.isSuccess()+':'+String.join(o,'|');
System.debug('OBS|'+r);
