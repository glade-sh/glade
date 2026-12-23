@IsTest
private class LhThreeRowProbe {
    static String partial(SObject item) {
        Database.SaveResult result = Database.insert(item, false);
        return result.isSuccess() ? 'SUCCESS' : String.valueOf(result.getErrors()[0].getStatusCode());
    }
    static String statement(List<SObject> items) {
        try {
            insert items;
            return 'SUCCESS';
        } catch (DmlException ex) {
            return String.valueOf(ex.getDmlType(0));
        }
    }
    static SObject loaded(String name) {
        SObject item = Schema.getGlobalDescribe().get('EnhancedLetterhead').newSObject(null, true);
        item.put('Name', name);
        return item;
    }
    @IsTest
    static void probe() {
        System.assertEquals('FIELD_INTEGRITY_EXCEPTION', statement(new List<SObject>{ loaded('Sheet one'), loaded('Sheet two'), loaded('Sheet three') }));
    }
}
