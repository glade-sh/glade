Id absent = '001000000000001AAA';
Database.SaveResult lookup = Database.insert(new Contact(LastName='Juniper', AccountId=absent), false);
System.debug('G5=lookup:' + (lookup.isSuccess() ? 'ok' : String.valueOf(lookup.getErrors()[0].getStatusCode()) + ':' + lookup.getErrors()[0].getMessage()));
JuniperRow__c row = new JuniperRow__c(Name='Fern', Text__c='  alder  ', Key__c='fern');
insert row;
System.debug('G5=text:' + JSON.serialize([SELECT Text__c FROM JuniperRow__c WHERE Id=:row.Id].Text__c));
row.Key__c = 'abcdef';
Database.UpsertResult keyed = Database.upsert(row, JuniperRow__c.Fields.Key__c, false);
System.debug('G5=key:' + (keyed.isSuccess() ? 'ok' : String.valueOf(keyed.getErrors()[0].getStatusCode()) + ':' + keyed.getErrors()[0].getMessage()));
