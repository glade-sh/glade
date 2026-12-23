@IsTest
private class FlowCreateLookupPair {
    static String attempt(String lastName) {
        try {
            insert new Contact(LastName=lastName);
            return 'SUCCESS';
        } catch (DmlException failure) {
            String message = failure.getMessage();
            Integer start = message.indexOf('create records: ');
            Integer stop = message.indexOf(': id value of incorrect type');
            if (start < 0 || stop < 0) {
                return String.valueOf(failure.getDmlType(0));
            }
            return message.substring(start + 'create records: '.length(), stop);
        }
    }

    @IsTest
    static void probe() {
        String observed = 'reportsFirst:' + attempt('PairProbeOne') + ' accountFirst:' + attempt('PairProbeTwo');
        System.assertEquals('reportsFirst:FIELD_INTEGRITY_EXCEPTION: Account ID accountFirst:FIELD_INTEGRITY_EXCEPTION: Account ID', observed);
    }
}
