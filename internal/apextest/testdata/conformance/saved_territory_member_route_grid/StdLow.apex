@IsTest
private with sharing class StdLow {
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
        User std = GridWriter.standardUser();
        String observed = '';
        String cell;
        System.runAs(std) { cell = local(GridWriter.one(GridWriter.typed(zone))); }
        observed += 'testtyped:' + cell + ' ';
        System.runAs(std) { cell = local(GridWriter.one(GridWriter.plain(zone))); }
        observed += 'testplain:' + cell + ' ';
        System.runAs(std) { cell = GridWriter.attempt(GridWriter.one(GridWriter.typed(zone))); }
        observed += 'writertyped:' + cell + ' ';
        System.runAs(std) { cell = GridWriter.attempt(GridWriter.one(GridWriter.plain(zone))); }
        observed += 'writerplain:' + cell + ' ';
        System.runAs(std) { cell = GridSharedWriter.direct(GridWriter.one(GridWriter.typed(zone))); }
        observed += 'sharedtyped:' + cell + ' ';
        System.runAs(std) { cell = GridSharedWriter.direct(GridWriter.one(GridWriter.plain(zone))); }
        observed += 'sharedplain:' + cell + ' ';
        System.runAs(std) { cell = GridHop.hop(GridWriter.one(GridWriter.typed(zone))); }
        observed += 'hop:' + cell + ' ';
        System.runAs(std) { cell = GridWriter.attempt(GridWriter.two(GridWriter.plain(zone), GridWriter.typed(zone))); }
        observed += 'two:' + cell + ' ';
        System.runAs(std) { cell = GridWriter.attempt(GridWriter.one(GridWriter.loose(zone))); }
        observed += 'dynamic:' + cell + ' ';
        System.runAs(std) { cell = local(GridWriter.one(GridWriter.fromFlow(zone))); }
        observed += 'flow:' + cell + ' ';
        System.runAs(std) { cell = local(GridWriter.one(GridWriter.nullResource(zone))); }
        observed += 'nullres:' + cell + ' ';
        System.assertEquals('testtyped:0=INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST/TerritoryType; testplain:0=INVALID_FIELD/ServiceTerritoryId; writertyped:0=INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST/TerritoryType; writerplain:0=INVALID_FIELD/ServiceTerritoryId; sharedtyped:0=INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST/TerritoryType; sharedplain:0=INVALID_FIELD/ServiceTerritoryId; hop:0=INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST/TerritoryType; two:0=INVALID_FIELD/ServiceTerritoryId;1=INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST/TerritoryType; dynamic:0=INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST/TerritoryType; flow:0=INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST/TerritoryType; nullres:0=INVALID_FIELD/ServiceTerritoryId;', observed.trim());
    }
}
