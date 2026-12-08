Database.UpsertResult result = Database.upsert(new JuniperRow__c(Name='replace', Key__c='abc'), JuniperRow__c.Fields.Key__c, false);
System.debug('G5=upsert:' + (result.isSuccess() ? 'ok' : String.valueOf(result.getErrors()[0].getStatusCode()) + ':' + JSON.serialize(result.getErrors()[0].getFields()) + ':' + result.getErrors()[0].getMessage()));
System.debug('G5=created:' + result.isCreated());
