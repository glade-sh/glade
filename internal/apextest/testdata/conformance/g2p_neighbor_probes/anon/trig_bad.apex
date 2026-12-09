Database.SaveResult r = Database.insert(new Gq__c(Name = 'bad'), false); System.assert(false, 'OBS|' + r.getErrors()[0].getMessage());
