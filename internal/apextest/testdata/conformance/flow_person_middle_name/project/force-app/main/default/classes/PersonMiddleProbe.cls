@IsTest
private class PersonMiddleProbe {
    private static Schema.SObjectField middleField() {
        return Schema.SObjectType.Account.fields.getMap().get('MiddleName');
    }

    private static Map<String,Object> describeMiddle() {
        Schema.SObjectField token = middleField();
        Map<String,Object> row = new Map<String,Object>{'present' => token != null};
        if (token != null) {
            Schema.DescribeFieldResult d = token.getDescribe();
            row.put('name', d.getName());
            row.put('type', String.valueOf(d.getType()));
            row.put('accessible', d.isAccessible());
            row.put('createable', d.isCreateable());
            row.put('updateable', d.isUpdateable());
            row.put('nillable', d.isNillable());
        }
        return row;
    }

    private static Map<String,Object> saveResult(Database.SaveResult result, Id expectedId) {
        List<Object> errors = new List<Object>();
        for (Database.Error err : result.getErrors()) {
            errors.add(new Map<String,Object>{
                'statusCode' => String.valueOf(err.getStatusCode()),
                'message' => err.getMessage(),
                'fields' => err.getFields()
            });
        }
        return new Map<String,Object>{
            'success' => result.isSuccess(), 'hasId' => result.getId() != null,
            'matchesInputId' => expectedId == null ? null : expectedId == result.getId(),
            'errors' => errors
        };
    }

    private static List<Object> people() {
        Boolean hasMiddle = middleField() != null;
        String fields = 'Name,FirstName,LastName' + (hasMiddle ? ',MiddleName' : '');
        List<Object> rows = new List<Object>();
        for (SObject record : Database.query('SELECT ' + fields +
                ' FROM Account WHERE IsPersonAccount = true ORDER BY Name')) {
            Map<String,Object> row = new Map<String,Object>{
                'Name' => record.get('Name'), 'FirstName' => record.get('FirstName'),
                'LastName' => record.get('LastName')
            };
            if (hasMiddle) {
                row.put('MiddleName', record.get('MiddleName'));
            }
            rows.add(row);
        }
        return rows;
    }

    private static void observePeople(Map<String,Object> row) {
        try {
            row.put('people', people());
        } catch (Exception err) {
            row.put('queryException', new List<String>{err.getTypeName(), err.getMessage()});
        }
    }

    private static void capture(Map<String,Object> row) {
        String evidence = 'PERSON_MIDDLE_ROW ' + JSON.serialize(row);
        System.debug(LoggingLevel.ERROR, evidence);
        // Emit a self-contained result through standard @IsTest result retrieval.
        System.assert(false, evidence);
    }

    @IsTest static void describeAccount() {
        capture(describeMiddle());
    }

    @IsTest static void caseUpdate() {
        Case c = new Case(Subject='before', Origin='Phone', Status='New');
        insert c;
        c.Subject = 'probe';
        Database.SaveResult r = Database.update(c, false);
        Map<String,Object> row = new Map<String,Object>{
            'caseResult' => saveResult(r, c.Id)
        };
        observePeople(row);
        capture(row);
    }

    @IsTest static void directPut() {
        Map<String,Object> row = new Map<String,Object>();
        String stage = 'RecordType query';
        try {
            RecordType person = [
                SELECT Id FROM RecordType
                WHERE SObjectType = 'Account' AND IsPersonType = true
                LIMIT 1
            ];
            Account account = new Account(RecordTypeId=person.Id, FirstName='Ada', LastName='Sample');
            stage = 'put';
            account.put('MiddleName','M');
            row.put('putAccepted', true);
            stage = 'insert';
            row.put('insertResult', saveResult(Database.insert(account, false), null));
        } catch (Exception err) {
            row.put('stage', stage);
            row.put('exception', new List<String>{err.getTypeName(), err.getMessage()});
        }
        observePeople(row);
        capture(row);
    }
}
