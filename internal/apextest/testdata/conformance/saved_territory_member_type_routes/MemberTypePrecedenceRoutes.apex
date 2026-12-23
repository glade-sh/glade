@IsTest
private with sharing class MemberTypePrecedenceRoutes implements ZoneRelay.Action {
    List<SObject> pending;
    MemberTypePrecedenceRoutes(List<SObject> rows) { pending = rows; }
    public String save() { return attempt(pending); }

    static String attempt(List<SObject> rows) {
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

    static ServiceTerritoryMember typeAndLatitude(Id zoneId) {
        ServiceTerritoryMember row = member(zoneId);
        row.TerritoryType = 'Unknown'; row.Latitude = 95; row.Longitude = 0;
        return row;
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
        observed += 'sharing:' + attempt(new List<ServiceTerritoryMember>{typeAndLatitude(zone)}) + ' ';
        observed += 'second:' + attempt(new List<ServiceTerritoryMember>{member(zone), typeAndLatitude(zone)}) + ' ';
        ServiceTerritoryMember hours = member(zone); hours.TerritoryType = 'Unknown'; hours.OperatingHoursId = UserInfo.getUserId();
        observed += 'three:' + attempt(new List<ServiceTerritoryMember>{typeAndLatitude(zone), member(zone), hours}) + ' ';
        ServiceTerritoryMember flowRow = new ServiceTerritoryMember(City=String.valueOf(zone), EffectiveStartDate=System.now(), TerritoryType='Unknown', Latitude=95, Longitude=0);
        observed += 'flow:' + attempt(new List<ServiceTerritoryMember>{flowRow}) + ' ';
        observed += 'relay:' + ZoneRelay.relay(new MemberTypePrecedenceRoutes(new List<SObject>{typeAndLatitude(zone)})) + ' ';
        observed += 'olderinsert:' + ZoneRelay.direct(new List<SObject>{typeAndLatitude(zone)}) + ' ';
        SObject loose = Schema.getGlobalDescribe().get('ServiceTerritoryMember').newSObject();
        loose.put('ServiceTerritoryId', zone); loose.put('EffectiveStartDate', System.now());
        loose.put('TerritoryType', 'Unknown'); loose.put('OperatingHoursId', UserInfo.getUserId());
        observed += 'dynamic:' + attempt(new List<SObject>{loose}) + ' ';
        User self = new User(Id=UserInfo.getUserId());
        String asSelf;
        System.runAs(self) { asSelf = attempt(new List<ServiceTerritoryMember>{typeAndLatitude(zone)}); }
        observed += 'runas:' + asSelf;
        System.assertEquals('sharing:0=INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST/TerritoryType; second:0=INVALID_FIELD/ServiceTerritoryId;1=INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST/TerritoryType; three:0=INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST/TerritoryType;1=INVALID_FIELD/ServiceTerritoryId;2=INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST/TerritoryType; flow:0=INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST/TerritoryType; relay:0=INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST/TerritoryType; olderinsert:0=REQUIRED_FIELD_MISSING/ServiceResourceId; dynamic:0=INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST/TerritoryType; runas:0=REQUIRED_FIELD_MISSING/ServiceResourceId;', observed);
    }
}
