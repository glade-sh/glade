String r;
try{gladens004__GladeRtObj__c x=new gladens004__GladeRtObj__c(Name='n1');insert x;
x=[SELECT RecordType.DeveloperName FROM gladens004__GladeRtObj__c WHERE Id=:x.Id];r='ok:'+x.RecordType.DeveloperName;}
catch(Exception e){r=e.getTypeName()+':'+e.getMessage();}
System.debug('OBS|'+r);
