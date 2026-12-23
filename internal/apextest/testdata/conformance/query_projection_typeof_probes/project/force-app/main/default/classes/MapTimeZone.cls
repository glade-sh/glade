@IsTest(SeeAllData=false)
private without sharing class MapTimeZone {
    @IsTest static void inspectResult() {
        Account a = new Account(Name = 'Sample', Phone = '555-0100');
        insert as system a;
        Task t = new Task(Subject = 'Sample', WhatId = a.Id);
        insert as system t;
        Id tid = t.Id;
        String result;
        try {
            List<SObject> rows = Database.queryWithBinds('SELECT Id, FORMAT(convertTimezone(CreatedDate)), TYPEOF What WHEN Account THEN Phone END FROM Task WHERE Id = :tid', new Map<String, Object>{'tid' => tid}, AccessLevel.SYSTEM_MODE);
            result = 'rows=' + rows.size();
        } catch (QueryException e) {
            result = e.getTypeName() + ': ' + e.getMessage();
        }
        System.assertEquals('System.QueryException: Invalid aggregate function: convertTimezone', result);
    }
}
