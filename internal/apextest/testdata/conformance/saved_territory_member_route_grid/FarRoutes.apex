@IsTest
private with sharing class FarRoutes {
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
        cell = local(GridWriter.one(GridWriter.nullResource(zone)));
        observed += 'nullres:' + cell + ' ';
        cell = GridSharedWriter.direct(GridWriter.one(GridWriter.typed(zone)));
        observed += 'shared:' + cell + ' ';
        cell = GridSharedWriter.direct(GridWriter.one(GridWriter.plain(zone)));
        observed += 'sharedplain:' + cell + ' ';
        cell = GridHop.hop(GridWriter.one(GridWriter.typed(zone)));
        observed += 'hop:' + cell + ' ';
        System.runAs(self) { System.runAs(self) { cell = local(GridWriter.one(GridWriter.typed(zone))); } }
        observed += 'nested:' + cell + ' ';
        System.runAs(admin) { cell = local(GridWriter.one(GridWriter.plain(zone))); }
        observed += 'otheradmin:' + cell + ' ';
        System.runAs(self) { cell = GridWriter.attempt(GridWriter.one(GridWriter.typed(zone))); }
        observed += 'runaswriter:' + cell + ' ';
        System.runAs(self) { cell = GridSharedWriter.direct(GridWriter.one(GridWriter.plain(zone))); }
        observed += 'runasshared:' + cell + ' ';
        cell = GridWriter.direct(GridWriter.two(GridWriter.plain(zone), GridWriter.typed(zone)));
        observed += 'two:' + cell + ' ';
        System.runAs(self) { cell = local(new List<SObject>{GridWriter.typed(zone), GridWriter.plain(zone), GridWriter.typed(zone)}); }
        observed += 'three:' + cell + ' ';
        cell = GridWriter.direct(GridWriter.one(GridWriter.loose(zone)));
        observed += 'dynamic:' + cell + ' ';
        System.runAs(self) { cell = local(GridWriter.one(GridWriter.loose(zone))); }
        observed += 'runasdynamic:' + cell + ' ';
        System.runAs(self) { cell = local(GridWriter.one(GridWriter.fromFlow(zone))); }
        observed += 'flow:' + cell + ' ';
        cell = GridWriter.viaTrigger();
        observed += 'trigger:' + cell + ' ';
        System.runAs(self) { cell = GridWriter.attempt(GridWriter.one(GridWriter.nullResource(zone))); }
        observed += 'runasnullres:' + cell + ' ';
        System.runAs(self) { cell = local(GridWriter.one(GridWriter.latOnly(zone))); }
        observed += 'runaslatonly:' + cell + ' ';
        System.runAs(self) { cell = local(GridWriter.one(GridWriter.typeHours(zone))); }
        observed += 'runastypehours:' + cell + ' ';
        cell = GridWriter.direct(GridWriter.one(GridWriter.lateEnd(zone)));
        observed += 'writerlateend:' + cell + ' ';
        cell = GridWriter.direct(GridWriter.one(GridWriter.lonBad(zone)));
        observed += 'writerlonbad:' + cell + ' ';
        cell = GridSharedWriter.direct(GridWriter.two(GridWriter.plain(zone), GridWriter.latOnly(zone)));
        observed += 'sharedlaterow:' + cell + ' ';
        System.assertEquals('nullres:0=INVALID_FIELD/ServiceTerritoryId; shared:0=INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST/TerritoryType; sharedplain:0=INVALID_FIELD/ServiceTerritoryId; hop:0=INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST/TerritoryType; nested:0=INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST/TerritoryType; otheradmin:0=INVALID_FIELD/ServiceTerritoryId; runaswriter:0=INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST/TerritoryType; runasshared:0=INVALID_FIELD/ServiceTerritoryId; two:0=INVALID_FIELD/ServiceTerritoryId;1=INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST/TerritoryType; three:0=INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST/TerritoryType;1=INVALID_FIELD/ServiceTerritoryId;2=INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST/TerritoryType; dynamic:0=INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST/TerritoryType; runasdynamic:0=INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST/TerritoryType; flow:0=INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST/TerritoryType; trigger:0=INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST/TerritoryType; runasnullres:0=INVALID_FIELD/ServiceTerritoryId; runaslatonly:0=NUMBER_OUTSIDE_VALID_RANGE/Latitude; runastypehours:0=INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST/TerritoryType; writerlateend:0=FIELD_INTEGRITY_EXCEPTION/EffectiveEndDate; writerlonbad:0=NUMBER_OUTSIDE_VALID_RANGE/Longitude; sharedlaterow:0=INVALID_FIELD/ServiceTerritoryId;1=NUMBER_OUTSIDE_VALID_RANGE/Latitude;', observed.trim());
    }
}
