Map<String,Object> obs = new Map<String,Object>();
Schema.DescribeFieldResult dc = Contact.DoNotCall.getDescribe();
obs.put('describe',new List<Boolean>{dc.isAccessible(),dc.isCreateable(),dc.isUpdateable()});
try {
    List<Contact> contacts = [SELECT DoNotCall FROM Contact WITH USER_MODE LIMIT 1];
    obs.put('query','ok');
} catch (Exception ex) { obs.put('query',ex.getTypeName()); }
Savepoint initial = Database.setSavepoint();
try {
    insert as user new Contact(LastName='Glade native probe',DoNotCall=true);
    obs.put('insert','ok');
} catch (Exception ex) { obs.put('insert',ex.getTypeName()); }
Database.rollback(initial);
System.debug('OBS|'+JSON.serialize(obs));
