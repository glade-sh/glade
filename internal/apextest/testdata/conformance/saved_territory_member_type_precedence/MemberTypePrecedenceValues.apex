@IsTest
private without sharing class MemberTypePrecedenceValues {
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
        ServiceTerritoryMember a = member(zone); a.TerritoryType = 'Unknown'; a.Latitude = 95; a.Longitude = 200;
        observed += 'type+lat+lon:' + attempt(new List<ServiceTerritoryMember>{a}) + ' ';
        ServiceTerritoryMember b = member(zone); b.TerritoryType = 'Unknown'; b.Latitude = -95; b.Longitude = 0;
        observed += 'type+neglat:' + attempt(new List<ServiceTerritoryMember>{b}) + ' ';
        ServiceTerritoryMember c = member(zone); c.TerritoryType = 'Primary'; c.Latitude = 95; c.Longitude = 0;
        observed += 'label+lat:' + attempt(new List<ServiceTerritoryMember>{c}) + ' ';
        ServiceTerritoryMember d = member(zone); d.TerritoryType = 'Unknown'; d.Latitude = 95; d.Longitude = 0; d.OperatingHoursId = UserInfo.getUserId();
        observed += 'type+lat+hours:' + attempt(new List<ServiceTerritoryMember>{d}) + ' ';
        ServiceTerritoryMember e = member(zone); e.TerritoryType = 'Unknown'; e.Latitude = 95; e.Longitude = 0; e.EffectiveEndDate = System.now().addDays(-1);
        observed += 'type+lat+dates:' + attempt(new List<ServiceTerritoryMember>{e}) + ' ';
        ServiceTerritoryMember f = member(zone); f.TerritoryType = 'Unknown'; f.OperatingHoursId = UserInfo.getUserId(); f.EffectiveEndDate = System.now().addDays(-1);
        observed += 'type+hours+dates:' + attempt(new List<ServiceTerritoryMember>{f}) + ' ';
        ServiceTerritoryMember g = member(zone); g.TerritoryType = 'Unknown'; g.GeocodeAccuracy = 'Bogus'; g.Latitude = 95; g.Longitude = 0;
        observed += 'type+geocode+lat:' + attempt(new List<ServiceTerritoryMember>{g});
        System.assertEquals('type+lat+lon:0=INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST/TerritoryType; type+neglat:0=INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST/TerritoryType; label+lat:0=INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST/TerritoryType; type+lat+hours:0=INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST/TerritoryType; type+lat+dates:0=INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST/TerritoryType; type+hours+dates:0=INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST/TerritoryType; type+geocode+lat:0=INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST/TerritoryType;', observed);
    }
}
