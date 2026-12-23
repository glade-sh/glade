@IsTest
private with sharing class MemberFieldErrorOrigin {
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
        ServiceTerritoryMember a = member(zone); a.Latitude = 95; a.Longitude = 0;
        observed += 'sharing:' + attempt(new List<ServiceTerritoryMember>{a}) + ' ';
        ServiceTerritoryMember b = new ServiceTerritoryMember(City=String.valueOf(zone), EffectiveStartDate=System.now(), Latitude=95, Longitude=0);
        observed += 'flowcoord:' + attempt(new List<ServiceTerritoryMember>{b}) + ' ';
        ServiceTerritoryMember c = new ServiceTerritoryMember(City=String.valueOf(zone), EffectiveStartDate=System.now(), TerritoryType='Unknown');
        observed += 'flowtype:' + attempt(new List<ServiceTerritoryMember>{c});
        System.assertEquals('sharing:0=NUMBER_OUTSIDE_VALID_RANGE/Latitude; flowcoord:0=NUMBER_OUTSIDE_VALID_RANGE/Latitude; flowtype:0=INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST/TerritoryType;', observed);
    }
}
