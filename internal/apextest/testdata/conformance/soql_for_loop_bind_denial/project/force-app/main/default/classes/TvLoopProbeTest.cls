@IsTest
private class TvLoopProbeTest {
    static String describe(Exception e) {
        String s = e.getTypeName() + '|' + e.getMessage();
        if (e instanceof QueryException) {
            s += '|' + ((QueryException) e).getInaccessibleFields();
        }
        return s;
    }
    static void seed(Integer count) {
        List<TvLog__c> rows = new List<TvLog__c>();
        for (Integer i = 0; i < count; i++) { rows.add(new TvLog__c(Name = 'k' + i)); }
        insert rows;
    }
    @IsTest static void loopBind() {
        String s;
        try { s = 'OK|' + TvLoop.loopBind('k%'); } catch (Exception e) { s = describe(e); }
        System.assert(false, 'TV|loopBind|' + s);
    }
    @IsTest static void loopNoBind() {
        String s;
        try { s = 'OK|' + TvLoop.loopNoBind(); } catch (Exception e) { s = describe(e); }
        System.assert(false, 'TV|loopNoBind|' + s);
    }
    @IsTest static void loopTwoBinds() {
        String s;
        try { s = 'OK|' + TvLoop.loopTwoBinds('k%', 'x'); } catch (Exception e) { s = describe(e); }
        System.assert(false, 'TV|loopTwoBinds|' + s);
    }
    @IsTest static void loopList() {
        String s;
        try { s = 'OK|' + TvLoop.loopList('k%'); } catch (Exception e) { s = describe(e); }
        System.assert(false, 'TV|loopList|' + s);
    }
    @IsTest static void loopSecond() {
        String s;
        try { s = 'OK|' + TvLoop.loopSecond('k%'); } catch (Exception e) { s = describe(e); }
        System.assert(false, 'TV|loopSecond|' + s);
    }
    @IsTest static void assignBind() {
        String s;
        try { s = 'OK|' + TvLoop.assignBind('k%'); } catch (Exception e) { s = describe(e); }
        System.assert(false, 'TV|assignBind|' + s);
    }
    @IsTest static void loopDynamic() {
        String s;
        try { s = 'OK|' + TvLoop.loopDynamic('k%'); } catch (Exception e) { s = describe(e); }
        System.assert(false, 'TV|loopDynamic|' + s);
    }
    @IsTest static void loopWhereOnly() {
        String s;
        try { s = 'OK|' + TvLoop.loopWhereOnly('x'); } catch (Exception e) { s = describe(e); }
        System.assert(false, 'TV|loopWhereOnly|' + s);
    }
    @IsTest static void loopSystemMode() {
        String s;
        try { s = 'OK|' + TvLoop.loopSystemMode('k%'); } catch (Exception e) { s = describe(e); }
        System.assert(false, 'TV|loopSystemMode|' + s);
    }
    @IsTest static void loopUserMode() {
        String s;
        try { s = 'OK|' + TvLoop.loopUserMode('k%'); } catch (Exception e) { s = describe(e); }
        System.assert(false, 'TV|loopUserMode|' + s);
    }
    @IsTest static void loopWithSharing() {
        String s;
        try { s = 'OK|' + TvLoopWith.loopBind('k%'); } catch (Exception e) { s = describe(e); }
        System.assert(false, 'TV|loopWithSharing|' + s);
    }
    @IsTest static void loopWithoutSharing() {
        String s;
        try { s = 'OK|' + TvLoopWithout.loopBind('k%'); } catch (Exception e) { s = describe(e); }
        System.assert(false, 'TV|loopWithoutSharing|' + s);
    }
    @IsTest static void loopOneRow() {
        String s;
        try { seed(1); s = 'OK|' + TvLoop.loopBind('k%'); } catch (Exception e) { s = describe(e); }
        System.assert(false, 'TV|loopOneRow|' + s);
    }
    @IsTest static void loopTwoRows() {
        String s;
        try { seed(2); s = 'OK|' + TvLoop.loopBind('k%'); } catch (Exception e) { s = describe(e); }
        System.assert(false, 'TV|loopTwoRows|' + s);
    }
    @IsTest static void loopRunAs() {
        String s;
        System.runAs(new User(Id = UserInfo.getUserId())) {
            try { s = 'OK|' + TvLoop.loopBind('k%'); } catch (Exception e) { s = describe(e); }
        }
        System.assert(false, 'TV|loopRunAs|' + s);
    }
    @IsTest static void loopInTest() {
        String s;
        String p = 'k%';
        try {
            Integer n = 0;
            for (TvLog__c r : [SELECT Name, Phase__c FROM TvLog__c WHERE Name LIKE :p]) { n++; }
            s = 'OK|' + n;
        } catch (Exception e) { s = describe(e); }
        System.assert(false, 'TV|loopInTest|' + s);
    }
    @IsTest static void loopUncaught() {
        Integer n = TvLoop.loopBind('k%');
        System.assert(false, 'TV|loopUncaught|OK|' + n);
    }
}
