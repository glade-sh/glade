@IsTest
private class LoadedDefaultInsertTest {
    static String api = '__API__';

    static String expected(String field) {
        return Decimal.valueOf(api) >= 67 ? 'CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY|' + field : 'REQUIRED_FIELD_MISSING|';
    }

    @IsTest static void twoRows() {
        List<SObject> rows = new List<SObject>{
            FinanceTransaction.SObjectType.newSObject(null, true),
            FinanceTransaction.SObjectType.newSObject(null, true)
        };
        System.assertEquals(expected('CreationMode'), LoadedDefaultWithoutWriter.attempt(rows));
    }

    @IsTest static void typedCast() {
        FinanceTransaction row = (FinanceTransaction) FinanceTransaction.SObjectType.newSObject(null, true);
        String outcome = 'saved';
        try {
            insert row;
        } catch (DmlException error) {
            outcome = String.valueOf(error.getDmlType(0)) + '|' + String.join(error.getDmlFieldNames(0), ',');
        }
        System.assertEquals(expected('CreationMode'), outcome);
    }

    @IsTest static void withSharingHelper() {
        System.assertEquals(expected('CreationMode'), LoadedDefaultWithWriter.insertLoaded('FinanceTransaction', 1));
    }

    @IsTest static void withoutSharingHelper() {
        System.assertEquals(expected('CreationMode'), LoadedDefaultWithoutWriter.insertLoaded('FinanceTransaction', 1));
    }

    @IsTest static void inheritedSharingHelper() {
        System.assertEquals(expected('CreationMode'), LoadedDefaultInheritedWriter.insertLoaded('FinanceTransaction', 1));
    }

    @IsTest static void orderTwoRows() {
        System.assertEquals(expected('TotalAmount'), LoadedDefaultWithoutWriter.insertLoaded('Order', 2));
    }
}
