@IsTest
private with sharing class MemberInputRouteEdges {
    static String attempt(List<SObject> rows) {
        try { insert rows; return 'SUCCESS'; }
        catch (DmlException failure) { return EdgeWriter.format(failure); }
    }
    static List<SObject> plain(Id zone) {
        return new List<SObject>{new ServiceTerritoryMember(ServiceTerritoryId=zone, EffectiveStartDate=System.now())};
    }
    static List<SObject> typed(Id zone) {
        return new List<SObject>{new ServiceTerritoryMember(ServiceTerritoryId=zone, EffectiveStartDate=System.now(), TerritoryType='Unknown', Latitude=95, Longitude=0)};
    }
    @IsTest
    static void probe() {
        OperatingHours hours = new OperatingHours(Name='Local', TimeZone='America/Los_Angeles');
        insert hours;
        ServiceTerritory territory = new ServiceTerritory(Name='Cove', OperatingHoursId=hours.Id);
        insert territory;
        Id zone = territory.Id;
        Profile admin = [SELECT Id FROM Profile WHERE Name = 'System Administrator' LIMIT 1];
        String tag = String.valueOf(Crypto.getRandomInteger()).replace('-', 'n');
        User other = new User(Alias='mbrx', Email='member.edge@example.com', EmailEncodingKey='UTF-8', LastName='Edge', LanguageLocaleKey='en_US',
            LocaleSidKey='en_US', ProfileId=admin.Id, TimeZoneSidKey='America/Los_Angeles', UserName='member.edge' + tag + '@example.com.invalid');
        String observed = '';
        observed += 'sharedwriter:' + EdgeSharedWriter.direct(typed(zone)) + ' ';
        observed += 'twohop:' + EdgeHop.forward(typed(zone)) + ' ';
        observed += 'writerplain:' + EdgeWriter.direct(plain(zone)) + ' ';
        String cell;
        System.runAs(new User(Id=UserInfo.getUserId())) { cell = attempt(plain(zone)); }
        observed += 'runasplain:' + cell + ' ';
        System.runAs(new User(Id=UserInfo.getUserId())) { System.runAs(new User(Id=UserInfo.getUserId())) { cell = attempt(typed(zone)); } }
        observed += 'nested:' + cell + ' ';
        System.runAs(new User(Id=UserInfo.getUserId())) { cell = EdgeWriter.direct(typed(zone)); }
        observed += 'writerinrunas:' + cell + ' ';
        System.runAs(other) { cell = attempt(typed(zone)); }
        observed += 'runasother:' + cell;
        String missing = '0=REQUIRED_FIELD_MISSING/ServiceResourceId;';
        String typeErr = '0=INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST/TerritoryType;';
        System.assertEquals('sharedwriter:' + typeErr + ' twohop:' + typeErr + ' writerplain:' + missing + ' runasplain:' + missing
            + ' nested:' + missing + ' writerinrunas:' + missing + ' runasother:' + missing, observed);
    }
}
