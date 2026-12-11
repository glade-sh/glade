@IsTest private class ElmSetTest {
    @TestSetup static void prepare() {
        Map<String,Object> result = new Map<String,Object>{
            'alias'=>aliasVisit(false), 'copy'=>aliasVisit(true)};
        insert new Account(Name='Elm-setup',Description=JSON.serialize(result));
    }
    @IsTest static void body() {
        System.assert(false,'G6|'+JSON.serialize(new Map<String,Object>{
            'alias'=>aliasVisit(false), 'copy'=>aliasVisit(true)}));
    }
    @IsTest static void fromSetup() {
        System.assert(false,'G6|'+[SELECT Description FROM Account WHERE Name='Elm-setup'].Description);
    }
    SET_METHODS
}
