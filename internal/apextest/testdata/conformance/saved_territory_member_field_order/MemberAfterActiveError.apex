@IsTest
private without sharing class MemberAfterActiveError {
    @IsTest
    static void probe() {
        OperatingHours hours = new OperatingHours(Name='Local', TimeZone='America/Los_Angeles');
        insert hours;
        ServiceTerritory zone = new ServiceTerritory(Name='Cove', OperatingHoursId=hours.Id);
        insert zone;
        ServiceTerritory live = new ServiceTerritory(Name='Bay', OperatingHoursId=hours.Id, IsActive=true);
        insert live;
        ServiceTerritoryMember member = new ServiceTerritoryMember(
            ServiceTerritoryId=zone.Id,
            EffectiveStartDate=System.now()
        );
        List<ServiceTerritoryMember> members = new List<ServiceTerritoryMember>{member};
        members.add(0, new ServiceTerritoryMember(ServiceTerritoryId=live.Id, EffectiveStartDate=System.now()));
        String observed = 'SUCCESS';
        try {
            insert members;
        } catch (DmlException failure) {
            observed = '';
            for (Integer i = 0; i < failure.getNumDml(); i++) {
                observed += failure.getDmlIndex(i) + '=' + String.valueOf(failure.getDmlType(i)) + '|';
            }
        }
        System.assertEquals('0=REQUIRED_FIELD_MISSING|1=INVALID_FIELD|', observed);
    }
}
