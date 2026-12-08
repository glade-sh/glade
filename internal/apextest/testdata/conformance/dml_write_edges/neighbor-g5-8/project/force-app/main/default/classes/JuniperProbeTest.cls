@IsTest private class JuniperProbeTest {
    @IsTest static void probe() {
        System.runAs(new User(Id=UserInfo.getUserId())) {
            for (PermissionSet access : [SELECT Id FROM PermissionSet WHERE Name IN ('JuniperRowAccess', 'JuniperParentAccess')]) {
                if ([SELECT count() FROM PermissionSetAssignment WHERE AssigneeId = :UserInfo.getUserId() AND PermissionSetId = :access.Id] == 0) {
                    insert new PermissionSetAssignment(AssigneeId=UserInfo.getUserId(), PermissionSetId=access.Id);
                }
            }
        }
        List<String> observations = new List<String>();
        Id absent = '001000000000001AAA';
        Database.SaveResult lookup = Database.insert(new Contact(LastName='Juniper', AccountId=absent), false);
        observations.add('G5=lookup:' + (lookup.isSuccess() ? 'ok' : String.valueOf(lookup.getErrors()[0].getStatusCode()) + ':' + lookup.getErrors()[0].getMessage()));
        JuniperRow__c row = new JuniperRow__c(Name='Fern', Text__c='  alder  ', Key__c='fern');
        insert row;
        observations.add('G5=text:' + JSON.serialize([SELECT Text__c FROM JuniperRow__c WHERE Id=:row.Id].Text__c));
        row.Key__c = 'abcdef';
        Database.UpsertResult keyed = Database.upsert(row, JuniperRow__c.Fields.Key__c, false);
        observations.add('G5=key:' + (keyed.isSuccess() ? 'ok' : String.valueOf(keyed.getErrors()[0].getStatusCode()) + ':' + keyed.getErrors()[0].getMessage()));

        Assert.fail(JSON.serialize(observations));
    }
}
