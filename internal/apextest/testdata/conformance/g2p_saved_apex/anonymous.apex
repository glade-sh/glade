Savepoint baseline=Database.setSavepoint();
Account a=new Account(Name='V060-account');
Account c=new Account(Name='V060-control', Description='untouched');
insert new List<Account>{a,c};
System.debug(LoggingLevel.ERROR,'V060OBS|triggerAccount|' + [SELECT Description FROM Account WHERE Id=:a.Id].Description + '|' + [SELECT Description FROM Account WHERE Id=:c.Id].Description);
Contact d=new Contact(LastName='V060-contact');
Contact n=new Contact(LastName='V060-nested');
Contact k=new Contact(LastName='V060-control',Description='untouched');
insert new List<Contact>{d,n,k};
System.debug(LoggingLevel.ERROR,'V060OBS|triggerContact|' + [SELECT Description FROM Contact WHERE Id=:d.Id].Description + '|' + [SELECT Description FROM Contact WHERE Id=:n.Id].Description + '|' + [SELECT Description FROM Contact WHERE Id=:k.Id].Description);
Database.rollback(baseline);
String app, emptyModule, namedModule;
try { Schema.getAppDescribe('Sales'); app='ok'; } catch(Exception e) { app=e.getTypeName(); }
try { Schema.getModuleDescribe(); emptyModule='ok'; } catch(Exception e) { emptyModule=e.getTypeName(); }
try { Schema.getModuleDescribe('Sales'); namedModule='ok'; } catch(Exception e) { namedModule=e.getTypeName(); }
System.debug(LoggingLevel.ERROR,'V060OBS|describe|'+app+'|'+emptyModule+'|'+namedModule+'|'+Schema.getGlobalDescribe().containsKey('Account'));
