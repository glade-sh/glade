@IsTest
private with sharing class StdMemberLow {
    static String local(List<SObject> rows) {
        String observed = '';
        try {
            insert rows;
            observed = 'SUCCESS';
        } catch (DmlException failure) {
            for (Integer i = 0; i < failure.getNumDml(); i++) {
                observed += failure.getDmlIndex(i) + '=' + String.valueOf(failure.getDmlType(i)) + '/' + String.join(failure.getDmlFieldNames(i), ',') + ';';
            }
        } catch (Exception other) {
            observed = other.getTypeName() + '/' + String.valueOf(other.getMessage()).replace(' ', '_');
        }
        return observed;
    }
    @IsTest
    static void probe() {
        Id zone = StdWriter.inactiveZone();
        User other = StdWriter.standardUser();
        String observed = '';
        String cell;
        System.runAs(other) { cell = StdWriter.attempt(StdWriter.one(StdWriter.typed(zone))); }
        observed += 'writertyped:' + cell + ' ';
        System.runAs(other) { cell = StdWriter.attempt(StdWriter.one(StdWriter.plain(zone))); }
        observed += 'writerplain:' + cell + ' ';
        System.runAs(other) { cell = local(StdWriter.one(StdWriter.typed(zone))); }
        observed += 'testtyped:' + cell + ' ';
        System.runAs(other) { cell = StdSharedWriter.direct(StdWriter.one(StdWriter.typed(zone))); }
        observed += 'sharedtyped:' + cell;
        System.assertEquals('writertyped:0=INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST/TerritoryType; writerplain:0=INVALID_FIELD/ServiceTerritoryId; testtyped:0=REQUIRED_FIELD_MISSING/ServiceResourceId; sharedtyped:0=REQUIRED_FIELD_MISSING/ServiceResourceId;', observed);
    }
}
