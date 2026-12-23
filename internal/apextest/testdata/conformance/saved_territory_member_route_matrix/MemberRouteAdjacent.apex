@IsTest
private with sharing class MemberRouteAdjacent {
    static List<SObject> one(ServiceTerritoryMember row) { return new List<SObject>{row}; }
    @IsTest
    static void probe() {
        Id zone = MeshWriter.inactiveZone();
        String observed = '';
        observed += 'testtyped:' + MeshWriter.attempt(one(MeshWriter.typed(zone))) + ' ';
        observed += 'testplain:' + MeshWriter.attempt(one(MeshWriter.plain(zone))) + ' ';
        String cell;
        System.runAs(new User(Id=UserInfo.getUserId())) { cell = MeshWriter.attempt(one(MeshWriter.typed(zone))); }
        observed += 'runastyped:' + cell + ' ';
        System.runAs(new User(Id=UserInfo.getUserId())) { cell = MeshWriter.attempt(one(MeshWriter.plain(zone))); }
        observed += 'runasplain:' + cell + ' ';
        observed += 'writertyped:' + MeshWriter.direct(one(MeshWriter.typed(zone))) + ' ';
        observed += 'writerplain:' + MeshWriter.direct(one(MeshWriter.plain(zone)));
        System.assertEquals('testtyped:0=REQUIRED_FIELD_MISSING/ServiceResourceId; testplain:0=REQUIRED_FIELD_MISSING/ServiceResourceId; runastyped:0=REQUIRED_FIELD_MISSING/ServiceResourceId; runasplain:0=REQUIRED_FIELD_MISSING/ServiceResourceId; writertyped:0=REQUIRED_FIELD_MISSING/ServiceResourceId; writerplain:0=REQUIRED_FIELD_MISSING/ServiceResourceId;', observed);
    }
}
