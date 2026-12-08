@IsTest
private class InsertRowIndexProbe {
    private static void observe(Integer count, Integer denied, Boolean atomic) {
        Id profileId = [SELECT Id FROM Profile WHERE Name = 'Standard User' LIMIT 1].Id;
        User actor = new User(ProfileId = profileId, LastName = 'Observer', Alias = 'observe',
            Username = String.valueOf(Crypto.getRandomLong()) + UserInfo.getUserEmail(),
            Email = UserInfo.getUserEmail(), TimeZoneSidKey = 'America/Los_Angeles',
            LocaleSidKey = 'en_US', EmailEncodingKey = 'UTF-8', LanguageLocaleKey = 'en_US');
        insert actor;
        Id grantId = [SELECT Id FROM PermissionSet WHERE Name = 'BulkEditor' LIMIT 1].Id;
        insert new PermissionSetAssignment(AssigneeId = actor.Id, PermissionSetId = grantId);
        System.runAs(actor) {
            List<BulkProbe__c> rows = new List<BulkProbe__c>();
            for (Integer i = 0; i < count; i++) {
                BulkProbe__c row = new BulkProbe__c(Name = 'Row' + i, Mandatory__c = 'set');
                if (i == denied) {
                    row.Hidden__c = 'changed';
                }
                rows.add(row);
            }
            Map<String, Object> observation = new Map<String, Object>();
            try {
                List<Database.SaveResult> results = Database.insert(rows, atomic, AccessLevel.USER_MODE);
                List<Object> responses = new List<Object>();
                for (Database.SaveResult result : results) {
                    List<Object> errors = new List<Object>();
                    for (Database.Error error : result.getErrors()) {
                        errors.add(new Map<String, Object>{'status' => String.valueOf(error.getStatusCode()),
                            'message' => error.getMessage(), 'fields' => error.getFields()});
                    }
                    responses.add(new Map<String, Object>{'success' => result.isSuccess(), 'errors' => errors});
                }
                observation.put('results', responses);
            } catch (DmlException fault) {
                List<Object> details = new List<Object>();
                for (Integer i = 0; i < fault.getNumDml(); i++) {
                    details.add(new Map<String, Object>{'index' => fault.getDmlIndex(i),
                        'status' => String.valueOf(fault.getDmlStatusCode(i)), 'message' => fault.getDmlMessage(i)});
                }
                observation.put('exception', new Map<String, Object>{'type' => fault.getTypeName(),
                    'message' => fault.getMessage(), 'details' => details});
            }
            List<String> saved = new List<String>();
            for (BulkProbe__c stored : [SELECT Name FROM BulkProbe__c ORDER BY Name]) {
                saved.add(stored.Name);
            }
            observation.put('saved', saved);
            System.assert(false, 'OBS|' + JSON.serialize(observation));
        }
    }

    @IsTest static void partial2Control() { observe(2, -1, false); }
    @IsTest static void atomic2Control() { observe(2, -1, true); }
    @IsTest static void partial2At0() { observe(2, 0, false); }
    @IsTest static void atomic2At0() { observe(2, 0, true); }
    @IsTest static void partial2At1() { observe(2, 1, false); }
    @IsTest static void atomic2At1() { observe(2, 1, true); }
    @IsTest static void partial5Control() { observe(5, -1, false); }
    @IsTest static void atomic5Control() { observe(5, -1, true); }
    @IsTest static void partial5At0() { observe(5, 0, false); }
    @IsTest static void atomic5At0() { observe(5, 0, true); }
    @IsTest static void partial5At1() { observe(5, 1, false); }
    @IsTest static void atomic5At1() { observe(5, 1, true); }
    @IsTest static void partial5At2() { observe(5, 2, false); }
    @IsTest static void atomic5At2() { observe(5, 2, true); }
    @IsTest static void partial5At4() { observe(5, 4, false); }
    @IsTest static void atomic5At4() { observe(5, 4, true); }
    @IsTest static void partial10Control() { observe(10, -1, false); }
    @IsTest static void atomic10Control() { observe(10, -1, true); }
    @IsTest static void partial10At0() { observe(10, 0, false); }
    @IsTest static void atomic10At0() { observe(10, 0, true); }
    @IsTest static void partial10At1() { observe(10, 1, false); }
    @IsTest static void atomic10At1() { observe(10, 1, true); }
    @IsTest static void partial10At4() { observe(10, 4, false); }
    @IsTest static void atomic10At4() { observe(10, 4, true); }
    @IsTest static void partial10At5() { observe(10, 5, false); }
    @IsTest static void atomic10At5() { observe(10, 5, true); }
    @IsTest static void partial10At9() { observe(10, 9, false); }
    @IsTest static void atomic10At9() { observe(10, 9, true); }
}
