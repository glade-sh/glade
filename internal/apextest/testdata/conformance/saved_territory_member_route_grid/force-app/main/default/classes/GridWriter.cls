public without sharing class GridWriter {
    public static Id zoneId;
    public static String last;
    public static String direct(List<SObject> rows) { return attempt(rows); }
    public static String attempt(List<SObject> rows) {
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
    public static ServiceTerritoryMember plain(Id zone) {
        return new ServiceTerritoryMember(ServiceTerritoryId=zone, EffectiveStartDate=System.now());
    }
    public static ServiceTerritoryMember typed(Id zone) {
        ServiceTerritoryMember row = plain(zone);
        row.TerritoryType = 'Unknown'; row.Latitude = 95; row.Longitude = 0;
        return row;
    }
    public static SObject loose(Id zone) {
        SObject row = Schema.getGlobalDescribe().get('ServiceTerritoryMember').newSObject();
        row.put('ServiceTerritoryId', zone); row.put('EffectiveStartDate', System.now());
        row.put('TerritoryType', 'Unknown'); row.put('OperatingHoursId', UserInfo.getUserId());
        return row;
    }
    public static ServiceTerritoryMember fromFlow(Id zone) {
        return new ServiceTerritoryMember(City=String.valueOf(zone), EffectiveStartDate=System.now(), TerritoryType='Unknown', Latitude=95, Longitude=0);
    }
    public static ServiceTerritoryMember lateEnd(Id zone) {
        ServiceTerritoryMember row = plain(zone); row.EffectiveEndDate = Datetime.newInstanceGmt(4100, 1, 1, 0, 0, 0); return row;
    }
    public static ServiceTerritoryMember reversed(Id zone) {
        ServiceTerritoryMember row = plain(zone); row.EffectiveEndDate = System.now().addDays(-1); return row;
    }
    public static ServiceTerritoryMember noStart(Id zone) { return new ServiceTerritoryMember(ServiceTerritoryId=zone); }
    public static ServiceTerritoryMember hoursType(Id zone) {
        ServiceTerritoryMember row = plain(zone); row.OperatingHoursId = UserInfo.getUserId(); return row;
    }
    public static ServiceTerritoryMember latOnly(Id zone) { ServiceTerritoryMember row = plain(zone); row.Latitude = 95; return row; }
    public static ServiceTerritoryMember lonBad(Id zone) { ServiceTerritoryMember row = plain(zone); row.Latitude = 0; row.Longitude = -181; return row; }
    public static ServiceTerritoryMember typeHours(Id zone) {
        ServiceTerritoryMember row = plain(zone); row.TerritoryType = 'Unknown'; row.OperatingHoursId = UserInfo.getUserId(); return row;
    }
    public static ServiceTerritoryMember nullResource(Id zone) {
        return new ServiceTerritoryMember(ServiceTerritoryId=zone, EffectiveStartDate=System.now(), ServiceResourceId=null);
    }
    public static List<SObject> one(SObject a) { return new List<SObject>{a}; }
    public static List<SObject> two(SObject a, SObject b) { return new List<SObject>{a, b}; }
    public static Id inactiveZone() {
        OperatingHours hours = new OperatingHours(Name='Local', TimeZone='America/Los_Angeles');
        insert hours;
        ServiceTerritory zone = new ServiceTerritory(Name='Cove', OperatingHoursId=hours.Id);
        insert zone;
        zoneId = zone.Id;
        return zone.Id;
    }
    public static String viaTrigger() {
        last = 'NONE';
        insert new Contact(LastName='GridProbe');
        return last;
    }
    static User build(String profileName, String alias) {
        Profile p = [SELECT Id FROM Profile WHERE Name = :profileName LIMIT 1];
        String tag = String.valueOf(Crypto.getRandomInteger()).replace('-', 'n');
        return new User(Alias=alias, Email='grid.' + alias + '@example.com', EmailEncodingKey='UTF-8', LastName='Grid', LanguageLocaleKey='en_US',
            LocaleSidKey='en_US', ProfileId=p.Id, TimeZoneSidKey='America/Los_Angeles', UserName='grid.' + alias + tag + '@example.com.invalid');
    }
    public static User standardUser() { return build('Standard User', 'grds'); }
    public static User otherAdmin() { return build('System Administrator', 'grda'); }
}
