String r;
try{List<SObject> l=Database.query('SELECT gladens004__UngrantedNote__c FROM Contact WITH USER_MODE LIMIT 1');r='ok:'+l.size();}
catch(Exception e){r=e.getTypeName()+':'+e.getMessage();}
System.debug('OBS|'+r);
