@IsTest
private class LoadedDefaultBoundaryTest {
    static final String MISSING = 'REQUIRED_FIELD_MISSING|';

    static SObject loaded() {
        return FinanceTransaction.SObjectType.newSObject(null, true);
    }

    @IsTest
    static void runAsSelf() {
        System.runAs(new User(Id = UserInfo.getUserId())) {
            System.assertEquals(MISSING, LoadedDefaultWithoutWriter.insertLoaded('FinanceTransaction', 1));
        }
    }

    @IsTest
    static void queueable() {
        Test.startTest();
        System.enqueueJob(new LoadedDefaultJob(MISSING));
        Test.stopTest();
    }

    @IsTest
    static void triggerOrigin() {
        insert new Account(Name = 'Loaded default origin');
    }

    @IsTest
    static void databaseInsertAllOrNone() {
        String outcome = 'saved';
        try {
            Database.insert(new List<SObject>{ loaded() });
        } catch (DmlException error) {
            outcome = String.valueOf(error.getDmlType(0)) + '|' + String.join(error.getDmlFieldNames(0), ',');
        }
        System.assertEquals(MISSING, outcome);
    }

    @IsTest
    static void databaseInsertPartial() {
        Database.SaveResult result = Database.insert(new List<SObject>{ loaded() }, false)[0];
        Database.Error error = result.getErrors()[0];
        System.assertEquals('false|' + MISSING, result.isSuccess() + '|' + error.getStatusCode() + '|' + String.join(error.getFields(), ','));
    }
}
