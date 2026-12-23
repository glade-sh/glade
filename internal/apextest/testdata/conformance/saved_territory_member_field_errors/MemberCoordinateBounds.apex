@IsTest
private without sharing class MemberCoordinateBounds {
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
        ServiceTerritoryMember a = member(zone); a.Latitude = -95; a.Longitude = 0;
        observed += 'south:' + attempt(new List<ServiceTerritoryMember>{a}) + ' ';
        ServiceTerritoryMember b = member(zone); b.Latitude = 0; b.Longitude = 181;
        observed += 'east:' + attempt(new List<ServiceTerritoryMember>{b}) + ' ';
        ServiceTerritoryMember c = member(zone); c.Latitude = 0; c.Longitude = -181;
        observed += 'west:' + attempt(new List<ServiceTerritoryMember>{c}) + ' ';
        ServiceTerritoryMember d = member(zone); d.Latitude = 95;
        observed += 'latonly:' + attempt(new List<ServiceTerritoryMember>{d}) + ' ';
        ServiceTerritoryMember e = member(zone); e.Longitude = 200;
        observed += 'lononly:' + attempt(new List<ServiceTerritoryMember>{e}) + ' ';
        ServiceTerritoryMember f = member(zone); f.Latitude = 90.000001; f.Longitude = 0;
        observed += 'edge:' + attempt(new List<ServiceTerritoryMember>{f});
        System.assertEquals('south:0=NUMBER_OUTSIDE_VALID_RANGE/Latitude; east:0=NUMBER_OUTSIDE_VALID_RANGE/Longitude; west:0=NUMBER_OUTSIDE_VALID_RANGE/Longitude; latonly:0=NUMBER_OUTSIDE_VALID_RANGE/Latitude; lononly:0=NUMBER_OUTSIDE_VALID_RANGE/Longitude; edge:0=NUMBER_OUTSIDE_VALID_RANGE/Latitude;', observed);
    }
}
