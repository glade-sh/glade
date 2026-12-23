@IsTest
private with sharing class BelowGrid {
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
        Id zone = GridWriter.inactiveZone();
        User self = new User(Id=UserInfo.getUserId());
        User std = GridWriter.standardUser();
        User admin = GridWriter.otherAdmin();
        String observed = '';
        String cell;
        cell = local(GridWriter.one(GridWriter.typed(zone)));
        observed += 'testtyped:' + cell + ' ';
        cell = local(GridWriter.one(GridWriter.plain(zone)));
        observed += 'testplain:' + cell + ' ';
        System.runAs(self) { cell = local(GridWriter.one(GridWriter.typed(zone))); }
        observed += 'runastyped:' + cell + ' ';
        System.runAs(self) { cell = local(GridWriter.one(GridWriter.plain(zone))); }
        observed += 'runasplain:' + cell + ' ';
        cell = GridWriter.direct(GridWriter.one(GridWriter.typed(zone)));
        observed += 'writertyped:' + cell + ' ';
        cell = GridSharedWriter.direct(GridWriter.one(GridWriter.plain(zone)));
        observed += 'sharedplain:' + cell + ' ';
        System.runAs(std) { cell = local(GridWriter.one(GridWriter.typed(zone))); }
        observed += 'stdtyped:' + cell + ' ';
        System.assertEquals('testtyped:0=INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST/TerritoryType; testplain:0=INVALID_FIELD/ServiceTerritoryId; runastyped:0=REQUIRED_FIELD_MISSING/ServiceResourceId; runasplain:0=REQUIRED_FIELD_MISSING/ServiceResourceId; writertyped:0=REQUIRED_FIELD_MISSING/ServiceResourceId; sharedplain:0=REQUIRED_FIELD_MISSING/ServiceResourceId; stdtyped:0=REQUIRED_FIELD_MISSING/ServiceResourceId;', observed.trim());
    }
}
