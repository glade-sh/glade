public without sharing class StdWriter {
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
    public static List<SObject> one(ServiceTerritoryMember row) { return new List<SObject>{row}; }
    public static Id inactiveZone() {
        OperatingHours hours = new OperatingHours(Name='Local', TimeZone='America/Los_Angeles');
        insert hours;
        ServiceTerritory zone = new ServiceTerritory(Name='Cove', OperatingHoursId=hours.Id);
        insert zone;
        return zone.Id;
    }
    public static User standardUser() {
        Profile standard = [SELECT Id FROM Profile WHERE Name = 'Standard User' LIMIT 1];
        String tag = String.valueOf(Crypto.getRandomInteger()).replace('-', 'n');
        return new User(Alias='stds', Email='std.member@example.com', EmailEncodingKey='UTF-8', LastName='Std', LanguageLocaleKey='en_US',
            LocaleSidKey='en_US', ProfileId=standard.Id, TimeZoneSidKey='America/Los_Angeles', UserName='std.member' + tag + '@example.com.invalid');
    }
}
