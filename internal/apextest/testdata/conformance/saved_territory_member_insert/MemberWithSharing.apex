@IsTest
private with sharing class MemberWithSharing {
    @IsTest
    static void probe() {
        OperatingHours hours = new OperatingHours(Name='Local', TimeZone='America/Los_Angeles');
        insert hours;
        ServiceTerritory zone = new ServiceTerritory(Name='Harbor', OperatingHoursId=hours.Id);
        insert zone;

        List<ServiceTerritoryMember> members = new List<ServiceTerritoryMember>{
            new ServiceTerritoryMember(
                ServiceTerritoryId=zone.Id,
                EffectiveStartDate=System.now()
            )
        };
        String observed = 'SUCCESS';
        try {
            insert members;
        } catch (DmlException failure) {
            observed = String.valueOf(failure.getDmlType(0));
        }
        System.assertEquals('INVALID_FIELD', observed);
    }
}
