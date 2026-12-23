@IsTest
private class LoadedDefaultEdgeTest {
    static String api = '__API__';
    static final String MISSING = 'REQUIRED_FIELD_MISSING|';

    static String expected(String field) {
        return Decimal.valueOf(api) >= 67 ? 'CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY|' + field : MISSING;
    }

    static String describeError(DmlException error) {
        return String.valueOf(error.getDmlType(0)) + '|' + String.join(error.getDmlFieldNames(0), ',');
    }

    static SObject loaded(String objectName) {
        SObject row = Schema.getGlobalDescribe().get(objectName.toLowerCase()).newSObject(null, true);
        if (objectName == 'Order') {
            row.put('EffectiveDate', Date.newInstance(2026, 1, 1));
            row.put('Status', 'Draft');
        }
        return row;
    }

    @IsTest static void runAsSelfWithout() {
        String outcome;
        System.runAs(new User(Id = UserInfo.getUserId())) {
            outcome = LoadedDefaultWithoutWriter.insertLoaded('FinanceTransaction', 1);
        }
        System.assertEquals(expected('CreationMode'), outcome);
    }

    @IsTest static void runAsSelfWith() {
        String outcome;
        System.runAs(new User(Id = UserInfo.getUserId())) {
            outcome = LoadedDefaultWithWriter.insertLoaded('FinanceTransaction', 1);
        }
        System.assertEquals(expected('CreationMode'), outcome);
    }

    @IsTest static void runAsSelfDirect() {
        String outcome = 'saved';
        System.runAs(new User(Id = UserInfo.getUserId())) {
            try {
                insert loaded('FinanceTransaction');
            } catch (DmlException error) {
                outcome = describeError(error);
            }
        }
        System.assertEquals(expected('CreationMode'), outcome);
    }

    @IsTest static void runAsSelfOrder() {
        String outcome;
        System.runAs(new User(Id = UserInfo.getUserId())) {
            outcome = LoadedDefaultWithoutWriter.insertLoaded('Order', 1);
        }
        System.assertEquals(expected('TotalAmount'), outcome);
    }

    @IsTest static void queueable() {
        Test.startTest();
        System.enqueueJob(new LoadedDefaultJob('FinanceTransaction', expected('CreationMode')));
        Test.stopTest();
    }

    @IsTest static void queueableOrder() {
        Test.startTest();
        System.enqueueJob(new LoadedDefaultJob('Order', expected('TotalAmount')));
        Test.stopTest();
    }

    @IsTest static void triggerOrigin() {
        insert new Account(Name = 'Loaded default origin');
    }

    @IsTest static void databaseInsertAllOrNone() {
        String outcome = 'saved';
        try {
            Database.insert(new List<SObject>{ loaded('FinanceTransaction') });
        } catch (DmlException error) {
            outcome = describeError(error);
        }
        System.assertEquals(expected('CreationMode'), outcome);
    }

    @IsTest static void databaseInsertPartial() {
        Database.SaveResult result = Database.insert(new List<SObject>{ loaded('FinanceTransaction') }, false)[0];
        Database.Error error = result.getErrors()[0];
        System.assertEquals('false|' + expected('CreationMode'), result.isSuccess() + '|' + error.getStatusCode() + '|' + String.join(error.getFields(), ','));
    }

    @IsTest static void databaseInsertPartialOrder() {
        Database.SaveResult result = Database.insert(new List<SObject>{ loaded('Order') }, false)[0];
        Database.Error error = result.getErrors()[0];
        System.assertEquals('false|' + expected('TotalAmount'), result.isSuccess() + '|' + error.getStatusCode() + '|' + String.join(error.getFields(), ','));
    }

    @IsTest static void threeRowsInherited() {
        List<SObject> rows = new List<SObject>{ loaded('FinanceTransaction'), loaded('FinanceTransaction'), loaded('FinanceTransaction') };
        System.assertEquals(expected('CreationMode'), LoadedDefaultInheritedWriter.attempt(rows));
    }

    @IsTest static void directOneRow() {
        String outcome = 'saved';
        try {
            insert loaded('FinanceTransaction');
        } catch (DmlException error) {
            outcome = describeError(error);
        }
        System.assertEquals(expected('CreationMode'), outcome);
    }

    @IsTest static void unloadedControl() {
        String outcome = 'saved';
        try {
            insert FinanceTransaction.SObjectType.newSObject(null, false);
        } catch (DmlException error) {
            outcome = describeError(error);
        }
        System.assertEquals(MISSING, outcome);
    }
}
