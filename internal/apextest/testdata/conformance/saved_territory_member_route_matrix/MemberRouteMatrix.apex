@IsTest
private with sharing class MemberRouteMatrix {
    static List<SObject> rows(ServiceTerritoryMember a, ServiceTerritoryMember b) { return new List<SObject>{a, b}; }
    static SObject loose(Id zone) {
        SObject row = Schema.getGlobalDescribe().get('ServiceTerritoryMember').newSObject();
        row.put('ServiceTerritoryId', zone); row.put('EffectiveStartDate', System.now());
        row.put('TerritoryType', 'Unknown'); row.put('OperatingHoursId', UserInfo.getUserId());
        return row;
    }
    static SObject fromFlow(Id zone) {
        return new ServiceTerritoryMember(City=String.valueOf(zone), EffectiveStartDate=System.now(), TerritoryType='Unknown', Latitude=95, Longitude=0);
    }
    @IsTest
    static void probe() {
        Id zone = MeshWriter.inactiveZone();
        Profile standard = [SELECT Id FROM Profile WHERE Name = 'Standard User' LIMIT 1];
        String tag = String.valueOf(Crypto.getRandomInteger()).replace('-', 'n');
        User other = new User(Alias='mshs', Email='mesh.standard@example.com', EmailEncodingKey='UTF-8', LastName='Mesh', LanguageLocaleKey='en_US',
            LocaleSidKey='en_US', ProfileId=standard.Id, TimeZoneSidKey='America/Los_Angeles', UserName='mesh.standard' + tag + '@example.com.invalid');
        User self = new User(Id=UserInfo.getUserId());
        String observed = '';
        String cell;
        System.runAs(self) { cell = MeshWriter.attempt(rows(MeshWriter.plain(zone), MeshWriter.typed(zone))); }
        observed += 'runastwo:' + cell + ' ';
        System.runAs(self) { cell = MeshWriter.attempt(new List<SObject>{MeshWriter.typed(zone), MeshWriter.plain(zone), MeshWriter.typed(zone)}); }
        observed += 'runasthree:' + cell + ' ';
        System.runAs(self) { cell = MeshWriter.attempt(new List<SObject>{loose(zone)}); }
        observed += 'runasdynamic:' + cell + ' ';
        System.runAs(self) { cell = MeshWriter.attempt(new List<SObject>{fromFlow(zone)}); }
        observed += 'runasflow:' + cell + ' ';
        observed += 'writertwo:' + MeshWriter.direct(rows(MeshWriter.plain(zone), MeshWriter.typed(zone))) + ' ';
        observed += 'writerdynamic:' + MeshWriter.direct(new List<SObject>{loose(zone)}) + ' ';
        observed += 'writerflow:' + MeshWriter.direct(new List<SObject>{fromFlow(zone)}) + ' ';
        System.runAs(other) { cell = MeshWriter.attempt(new List<SObject>{MeshWriter.typed(zone)}); }
        observed += 'standardtyped:' + cell + ' ';
        System.runAs(other) { cell = MeshWriter.attempt(new List<SObject>{MeshWriter.plain(zone)}); }
        observed += 'standardplain:' + cell;
        System.assertEquals('runastwo:0=INVALID_FIELD/ServiceTerritoryId;1=INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST/TerritoryType; runasthree:0=INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST/TerritoryType;1=INVALID_FIELD/ServiceTerritoryId;2=INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST/TerritoryType; runasdynamic:0=INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST/TerritoryType; runasflow:0=INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST/TerritoryType; writertwo:0=INVALID_FIELD/ServiceTerritoryId;1=INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST/TerritoryType; writerdynamic:0=INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST/TerritoryType; writerflow:0=INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST/TerritoryType; standardtyped:0=REQUIRED_FIELD_MISSING/ServiceResourceId; standardplain:0=REQUIRED_FIELD_MISSING/ServiceResourceId;', observed);
    }
}
