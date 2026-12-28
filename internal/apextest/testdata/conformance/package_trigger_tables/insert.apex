Database.SaveResult a = Database.insert(new GladeRtObj__c(Name='local'),false);
Database.SaveResult b = Database.insert(new gladens004__GladeRtObj__c(Name='other'),false);
System.debug('OBS|'+a.isSuccess()+'|'+a.getErrors()[0].getMessage()+'|'+b.isSuccess());
