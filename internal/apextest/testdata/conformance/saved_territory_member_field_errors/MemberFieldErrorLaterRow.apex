@IsTest
private without sharing class MemberFieldErrorLaterRow {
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
        ServiceTerritoryMember a = member(zone);
        ServiceTerritoryMember b = member(zone); b.Latitude = 95; b.Longitude = 0;
        observed += 'plain+coord:' + attempt(new List<ServiceTerritoryMember>{a, b}) + ' ';
        ServiceTerritoryMember c = member(zone); c.TerritoryType = 'Unknown';
        ServiceTerritoryMember d = member(zone); d.Latitude = 95; d.Longitude = 0;
        ServiceTerritoryMember e = member(zone);
        observed += 'type+coord+plain:' + attempt(new List<ServiceTerritoryMember>{c, d, e});
        System.assertEquals('plain+coord:0=INVALID_FIELD/ServiceTerritoryId;1=NUMBER_OUTSIDE_VALID_RANGE/Latitude; type+coord+plain:0=INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST/TerritoryType;1=NUMBER_OUTSIDE_VALID_RANGE/Latitude;2=INVALID_FIELD/ServiceTerritoryId;', observed);
    }
}
