@IsTest
private with sharing class StdRoutes {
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
        System.runAs(std) { cell = GridWriter.attempt(GridWriter.one(GridWriter.plain(zone))); }
        observed += 'writerplain:' + cell + ' ';
        System.runAs(std) { cell = GridSharedWriter.direct(GridWriter.one(GridWriter.plain(zone))); }
        observed += 'sharedplain:' + cell + ' ';
        System.runAs(std) { cell = GridWriter.attempt(GridWriter.two(GridWriter.plain(zone), GridWriter.typed(zone))); }
        observed += 'two:' + cell + ' ';
        System.runAs(std) { cell = local(new List<SObject>{GridWriter.typed(zone), GridWriter.plain(zone), GridWriter.typed(zone)}); }
        observed += 'three:' + cell + ' ';
        System.runAs(std) { cell = GridWriter.attempt(GridWriter.one(GridWriter.loose(zone))); }
        observed += 'dynamic:' + cell + ' ';
        System.runAs(std) { cell = local(GridWriter.one(GridWriter.loose(zone))); }
        observed += 'testdynamic:' + cell + ' ';
        System.runAs(std) { cell = local(GridWriter.one(GridWriter.fromFlow(zone))); }
        observed += 'flow:' + cell + ' ';
        System.runAs(std) { cell = GridHop.hop(GridWriter.one(GridWriter.typed(zone))); }
        observed += 'hop:' + cell + ' ';
        System.runAs(self) { System.runAs(std) { cell = local(GridWriter.one(GridWriter.typed(zone))); } }
        observed += 'nested:' + cell + ' ';
        System.runAs(std) { System.runAs(self) { cell = local(GridWriter.one(GridWriter.typed(zone))); } }
        observed += 'stdthenadmin:' + cell + ' ';
        System.runAs(std) { System.runAs(std) { cell = local(GridWriter.one(GridWriter.plain(zone))); } }
        observed += 'stdnested:' + cell + ' ';
        System.runAs(std) { cell = local(GridWriter.one(GridWriter.lateEnd(zone))); }
        observed += 'lateend:' + cell + ' ';
        System.runAs(std) { cell = GridWriter.attempt(GridWriter.one(GridWriter.hoursType(zone))); }
        observed += 'hourstype:' + cell + ' ';
        System.runAs(std) { cell = local(GridWriter.one(GridWriter.latOnly(zone))); }
        observed += 'latonly:' + cell + ' ';
        System.runAs(std) { cell = local(GridWriter.one(GridWriter.lonBad(zone))); }
        observed += 'lonbad:' + cell + ' ';
        System.runAs(std) { cell = local(GridWriter.one(GridWriter.typeHours(zone))); }
        observed += 'typehours:' + cell + ' ';
        System.runAs(std) { cell = local(GridWriter.one(GridWriter.nullResource(zone))); }
        observed += 'nullres:' + cell + ' ';
        System.runAs(std) { cell = GridSharedWriter.direct(GridWriter.two(GridWriter.plain(zone), GridWriter.latOnly(zone))); }
        observed += 'laterow:' + cell + ' ';
        System.runAs(std) { cell = GridWriter.viaTrigger(); }
        observed += 'trigger:' + cell + ' ';
        System.assertEquals('writerplain:0=INVALID_FIELD/ServiceTerritoryId; sharedplain:0=INVALID_FIELD/ServiceTerritoryId; two:0=INVALID_FIELD/ServiceTerritoryId;1=INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST/TerritoryType; three:0=INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST/TerritoryType;1=INVALID_FIELD/ServiceTerritoryId;2=INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST/TerritoryType; dynamic:0=INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST/TerritoryType; testdynamic:0=INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST/TerritoryType; flow:0=INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST/TerritoryType; hop:0=INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST/TerritoryType; nested:0=INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST/TerritoryType; stdthenadmin:0=INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST/TerritoryType; stdnested:0=INVALID_FIELD/ServiceTerritoryId; lateend:0=FIELD_INTEGRITY_EXCEPTION/EffectiveEndDate; hourstype:0=FIELD_INTEGRITY_EXCEPTION/OperatingHoursId; latonly:0=NUMBER_OUTSIDE_VALID_RANGE/Latitude; lonbad:0=NUMBER_OUTSIDE_VALID_RANGE/Longitude; typehours:0=INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST/TerritoryType; nullres:0=INVALID_FIELD/ServiceTerritoryId; laterow:0=INVALID_FIELD/ServiceTerritoryId;1=NUMBER_OUTSIDE_VALID_RANGE/Latitude; trigger:0=INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST/TerritoryType;', observed.trim());
    }
}
