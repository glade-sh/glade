@IsTest
private without sharing class MemberTypeLookupPair {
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
        ServiceTerritoryMember a = member(zone); a.TerritoryType = 'Unknown'; a.OperatingHoursId = UserInfo.getUserId();
        try { a.put('TravelModeId', UserInfo.getUserId()); observed += 'type+hours+travel:' + attempt(new List<ServiceTerritoryMember>{a}) + ' '; }
        catch (SObjectException missingField) { observed += 'type+hours+travel:NOFIELD '; }
        ServiceTerritoryMember b = member(zone); b.TerritoryType = 'Unknown'; b.Latitude = 95; b.Longitude = 0;
        try { b.put('TravelModeId', UserInfo.getUserId()); observed += 'type+lat+travel:' + attempt(new List<ServiceTerritoryMember>{b}) + ' '; }
        catch (SObjectException missingField) { observed += 'type+lat+travel:NOFIELD '; }
        ServiceTerritoryMember c = member(zone); c.OperatingHoursId = UserInfo.getUserId();
        try { c.put('TravelModeId', UserInfo.getUserId()); observed += 'hours+travel:' + attempt(new List<ServiceTerritoryMember>{c}); }
        catch (SObjectException missingField) { observed += 'hours+travel:NOFIELD'; }
        System.assertEquals('type+hours+travel:0=INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST/TerritoryType; type+lat+travel:0=INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST/TerritoryType; hours+travel:0=FIELD_INTEGRITY_EXCEPTION/OperatingHoursId;', observed);
    }
}
