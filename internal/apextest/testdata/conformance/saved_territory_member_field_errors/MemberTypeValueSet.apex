@IsTest
private without sharing class MemberTypeValueSet {
    static String attempt(List<ServiceTerritoryMember> rows) {
        String observed = '';
        try {
            insert rows;
            observed = 'SUCCESS';
        } catch (DmlException failure) {
            for (Integer i = 0; i < failure.getNumDml(); i++) {
                observed += failure.getDmlIndex(i) + '=' + String.valueOf(failure.getDmlType(i)) + '/' + String.join(failure.getDmlFieldNames(i), ',') + ';';
            }
        } catch (Exception other) {
            observed = other.getTypeName();
        }
        return observed;
    }

    static ServiceTerritoryMember member(Id zoneId) {
        return new ServiceTerritoryMember(ServiceTerritoryId=zoneId, EffectiveStartDate=System.now());
    }

    static Id inactiveZone() {
        OperatingHours hours = new OperatingHours(Name='Local', TimeZone='America/Los_Angeles');
        insert hours;
        ServiceTerritory zone = new ServiceTerritory(Name='Cove', OperatingHoursId=hours.Id);
        insert zone;
        return zone.Id;
    }

    @IsTest
    static void probe() {
        Id zone = inactiveZone();
        String observed = '';
        for (String value : new List<String>{'P', 'R', 'S', 'p', 'Primary', 'Secondary'}) {
            ServiceTerritoryMember row = member(zone); row.TerritoryType = value;
            observed += value + ':' + attempt(new List<ServiceTerritoryMember>{row}) + ' ';
        }
        System.assertEquals('P:0=INVALID_FIELD/ServiceTerritoryId; R:0=INVALID_FIELD/ServiceTerritoryId; S:0=INVALID_FIELD/ServiceTerritoryId; p:0=INVALID_FIELD/ServiceTerritoryId; Primary:0=INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST/TerritoryType; Secondary:0=INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST/TerritoryType; ', observed);
    }
}
