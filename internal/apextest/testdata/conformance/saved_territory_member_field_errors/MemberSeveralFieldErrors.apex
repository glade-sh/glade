@IsTest
private without sharing class MemberSeveralFieldErrors {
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
        ServiceTerritoryMember a = member(zone); a.Latitude = 95; a.Longitude = 0; a.TerritoryType = 'Unknown';
        observed += 'coord+type:' + attempt(new List<ServiceTerritoryMember>{a}) + ' ';
        ServiceTerritoryMember b = member(zone); b.TerritoryType = 'Unknown'; b.OperatingHoursId = UserInfo.getUserId();
        observed += 'type+hours:' + attempt(new List<ServiceTerritoryMember>{b}) + ' ';
        ServiceTerritoryMember c = member(zone); c.Latitude = 95; c.Longitude = 0; c.OperatingHoursId = UserInfo.getUserId();
        observed += 'coord+hours:' + attempt(new List<ServiceTerritoryMember>{c}) + ' ';
        ServiceTerritoryMember d = member(zone); d.Latitude = 95; d.Longitude = 0; d.EffectiveEndDate = System.now().addDays(-1);
        observed += 'coord+dates:' + attempt(new List<ServiceTerritoryMember>{d});
        System.assertEquals('coord+type:0=NUMBER_OUTSIDE_VALID_RANGE/Latitude; type+hours:0=FIELD_INTEGRITY_EXCEPTION/OperatingHoursId; coord+hours:0=NUMBER_OUTSIDE_VALID_RANGE/Latitude; coord+dates:0=NUMBER_OUTSIDE_VALID_RANGE/Latitude;', observed);
    }
}
