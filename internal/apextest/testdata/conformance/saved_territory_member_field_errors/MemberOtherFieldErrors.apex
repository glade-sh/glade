@IsTest
private without sharing class MemberOtherFieldErrors {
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
        ServiceTerritoryMember a = member(zone); a.GeocodeAccuracy = 'Bogus';
        observed += 'geocode:' + attempt(new List<ServiceTerritoryMember>{a}) + ' ';
        ServiceTerritoryMember b = member(zone);
        try { b.put('TravelModeId', UserInfo.getUserId()); observed += 'travel:' + attempt(new List<ServiceTerritoryMember>{b}); }
        catch (SObjectException missingField) { observed += 'travel:NOFIELD'; }
        System.assertEquals('geocode:0=INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST/GeocodeAccuracy; travel:0=FIELD_INTEGRITY_EXCEPTION/TravelModeId;', observed);
    }
}
