String r;
try{Contact c=new Contact(LastName='nsq',gladens004__UngrantedNote__c='v');insert c;r='ok';}
catch(Exception e){r=e.getTypeName()+':'+e.getMessage();}
System.debug('OBS|'+r);
