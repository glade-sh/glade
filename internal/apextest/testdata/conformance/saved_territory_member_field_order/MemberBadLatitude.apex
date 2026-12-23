@IsTest
private without sharing class MemberBadLatitude {
    @IsTest
    static void probe() {
        OperatingHours hours = new OperatingHours(Name='Local', TimeZone='America/Los_Angeles');
        insert hours;
        ServiceTerritory zone = new ServiceTerritory(Name='Cove', OperatingHoursId=hours.Id);
        insert zone;

        ServiceTerritoryMember member = new ServiceTerritoryMember(
            ServiceTerritoryId=zone.Id,
            EffectiveStartDate=System.now(),
            Latitude=95,
            Longitude=0
        );
        List<ServiceTerritoryMember> members = new List<ServiceTerritoryMember>{member};

        String observed = 'SUCCESS';
        try {
            insert members;
        } catch (DmlException failure) {
            observed = String.valueOf(failure.getDmlType(0));
        }
        System.assertEquals('INVALID_FIELD', observed);
    }
}
