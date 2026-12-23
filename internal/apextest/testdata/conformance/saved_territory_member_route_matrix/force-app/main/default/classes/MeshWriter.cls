public without sharing class MeshWriter {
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
            observed = other.getTypeName();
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
    public static Id inactiveZone() {
        OperatingHours hours = new OperatingHours(Name='Local', TimeZone='America/Los_Angeles');
        insert hours;
        ServiceTerritory zone = new ServiceTerritory(Name='Cove', OperatingHoursId=hours.Id);
        insert zone;
        return zone.Id;
    }
}
