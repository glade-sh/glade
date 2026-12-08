@IsTest
private class NRvRollupTest_{apiMajor} {
    @IsTest static void alternateScales() {
        observe(false);
    }
    @IsTest static void extendedApi() {
        observe(true);
    }
    private static void observe(Boolean includeCurrencyTwo) {
        List<String> fields = new List<String>{'CurrencyZero__c', 'CurrencyThree__c', 'PercentSum__c', 'NumberSum__c'};
        if (includeCurrencyTwo) {
            fields.add('CurrencyTwo__c');
        }
        inspect('plain', new NRvRollParent__c(), fields);
        inspect('defaults-off', NRvRollParent__c.SObjectType.newSObject(null, false), fields);
        inspect('defaults-on', NRvRollParent__c.SObjectType.newSObject(null, true), fields);
        NRvRollParent__c rolled = NRvRollupControl.insertAndRead();
        inspect('accept-persisted', rolled, fields);
        try {
            rolled.get('NRvAbsent__c');
            System.debug(LoggingLevel.ERROR, 'INT6|rollup|reject-unknown-field|returned');
        } catch (Exception ex) {
            System.debug(LoggingLevel.ERROR, 'INT6|rollup|reject-unknown-field|' + ex.getTypeName());
        }
    }
    private static void inspect(String label, SObject record, List<String> fields) {
        for (String field : fields) {
            Decimal value = (Decimal) record.get(field);
            String lexical = value == null ? 'null' : String.valueOf(value);
            String scale = value == null ? 'null' : String.valueOf(value.scale());
            System.debug(LoggingLevel.ERROR, 'INT6|rollup|' + label + '|' + field + '|text=' + lexical
                + '|scale=' + scale + '|json=' + JSON.serialize(value));
        }
    }
}
