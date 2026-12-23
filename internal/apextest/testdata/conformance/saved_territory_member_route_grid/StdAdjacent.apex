@IsTest
private with sharing class StdAdjacent {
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
        System.runAs(std) { cell = local(GridWriter.one(GridWriter.typed(zone))); }
        observed += 'testtyped:' + cell + ' ';
        System.runAs(std) { cell = local(GridWriter.one(GridWriter.plain(zone))); }
        observed += 'testplain:' + cell + ' ';
        System.runAs(std) { cell = GridWriter.attempt(GridWriter.one(GridWriter.typed(zone))); }
        observed += 'writertyped:' + cell + ' ';
        System.runAs(std) { cell = GridSharedWriter.direct(GridWriter.one(GridWriter.typed(zone))); }
        observed += 'sharedtyped:' + cell + ' ';
        System.assertEquals('testtyped:0=REQUIRED_FIELD_MISSING/ServiceResourceId; testplain:0=REQUIRED_FIELD_MISSING/ServiceResourceId; writertyped:0=REQUIRED_FIELD_MISSING/ServiceResourceId; sharedtyped:0=REQUIRED_FIELD_MISSING/ServiceResourceId;', observed.trim());
    }
}
