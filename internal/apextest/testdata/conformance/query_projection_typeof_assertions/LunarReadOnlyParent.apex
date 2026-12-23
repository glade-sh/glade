@IsTest(SeeAllData=false)
private without sharing class LunarReadOnlyParent {
    @TestSetup
    static void prepare() {
        Profile p = [SELECT Id FROM Profile WHERE Name = 'Minimum Access - Salesforce' WITH SYSTEM_MODE];
        User actor = new User(
            Alias = 'orbitr', LastName = 'OrbitReader', ProfileId = p.Id,
            Email = 'orbit@example.invalid', EmailEncodingKey = 'UTF-8', LanguageLocaleKey = 'en_US',
            LocaleSidKey = 'en_US', TimeZoneSidKey = 'GMT',
            Username = 'lunarreadonlyparent.' + UserInfo.getOrganizationId() + '.' + System.now().getTime() + '@example.invalid'
        );
        insert as system actor;
        PermissionSet accessSet = [SELECT Id FROM PermissionSet WHERE Name = 'LunarParentRead' WITH SYSTEM_MODE];
        insert as system new PermissionSetAssignment(AssigneeId = actor.Id, PermissionSetId = accessSet.Id);
    }

    @IsTest static void observe() {
        User reader = [SELECT Id FROM User WHERE LastName = 'OrbitReader' WITH SYSTEM_MODE];
        OrbitCard__c card = new OrbitCard__c(Name = 'Card', Note__c = 'blue', OwnerId = reader.Id);
        insert as system card;
        Task taskRow = new Task(Subject = 'Read card', WhatId = card.Id, OwnerId = reader.Id);
        insert as system taskRow;
        Id taskKey = taskRow.Id;
        System.runAs(reader) {
            String observed;
            try {
                List<SObject> rows = Database.query('SELECT Id, TYPEOF What WHEN OrbitCard__c THEN Note__c END FROM Task WHERE Id = :taskKey WITH USER_MODE');
                observed = 'rows=' + rows.size();
            } catch (QueryException failure) {
                observed = failure.getTypeName() + ': ' + failure.getMessage();
            }
            System.assertEquals('System.QueryException: No such relation \'What\' on entity \'Task\'. If you are attempting to use a custom field, be sure to append the \'__c\' after the custom field name. Please reference your WSDL or the describe call for the appropriate names.', observed);
        }
    }
}
