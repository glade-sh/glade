CloneKeyFixture__c seed = new CloneKeyFixture__c(Name = 'Source');
insert seed;
CloneKeyFixture__c row = [SELECT Id, Name, ExtAuto__c FROM CloneKeyFixture__c WHERE Id = :seed.Id];
CloneKeyFixture__c copied = row.clone(true, true, false, true);
String observation = 'OBS|clone=' + copied.isClone() + ';source=' + (copied.getCloneSourceId() == null);
copied.Id = null;
copied.Name = 'Replacement';
observation += ';retained=' + (copied.ExtAuto__c == row.ExtAuto__c) + ';idCleared=' + (copied.Id == null);
Database.UpsertResult result = Database.upsert(copied, CloneKeyFixture__c.ExtAuto__c, false);
String sourceName = [SELECT Name FROM CloneKeyFixture__c WHERE Id = :seed.Id].Name;
observation += ';success=' + result.isSuccess() + ';same=' + (result.getId() == seed.Id) +
    ';created=' + result.isCreated() + ';sourceUnchanged=' + (sourceName == 'Source') +
    ';status=' + (result.isSuccess() ? 'OK' : String.valueOf(result.getErrors()[0].getStatusCode()));
System.assert(false, observation);
