@IsTest
private class ProbeStatusTest {
    @IsTest static void captureStatus() {
        Account initial = new Account(Name='Status example');
        insert initial;
        String beforeValue = [SELECT Description FROM Account WHERE Id=:initial.Id].Description;
        Savepoint beforePatch = Database.setSavepoint();
        RestContext.request = new RestRequest();
        RestContext.request.requestBody = Blob.valueOf(JSON.serialize(
            new Map<String,Object>{'id'=>initial.Id}));
        RestContext.response = new RestResponse();
        ProbeStatusEndpoint.updateStatus();
        Integer code = RestContext.response.statusCode;
        String afterPatch = [SELECT Description FROM Account WHERE Id=:initial.Id].Description;
        Database.rollback(beforePatch);
        String beforeDirect = [SELECT Description FROM Account WHERE Id=:initial.Id].Description;
        Database.SaveResult direct = Database.update(new Account(Id=initial.Id, Description='Updated'), false);
        String afterDirect = [SELECT Description FROM Account WHERE Id=:initial.Id].Description;
        System.assertEquals(null, beforeValue);
        System.assertEquals(204, code);
        System.assertEquals('Updated', afterPatch);
        System.assertEquals(null, beforeDirect);
        System.assertEquals(true, direct.isSuccess());
        System.assertEquals('Updated', afterDirect);
        System.debug('STATUS_ROW|' + beforeValue + '|' + code + '|' + afterPatch + '|' + beforeDirect + '|' + direct.isSuccess() + '|' + afterDirect + '|END');
    }
}
