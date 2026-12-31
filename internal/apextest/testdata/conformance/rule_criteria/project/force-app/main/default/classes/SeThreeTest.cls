@IsTest private class SeThreeTest {
    static final List<String> TEXT = new List<String>{ 'closed', 'Closed', 'CLOSED', 'Is closed', 'IS CLOSED', 'open', null };
    static void go(String k) {
        List<String> o = new List<String>(); for (String t : TEXT) { SeCase__c r = new SeCase__c(Name = 'r', Kind__c = k, Txt__c = t); Database.SaveResult s = Database.insert(r, false); o.add((t == null ? 'null' : t) + ': ' + (s.isSuccess() ? ([SELECT Hit__c FROM SeCase__c WHERE Id = :r.Id].Hit__c == null ? 'no' : 'FIRED') : 'FIRED ' + s.getErrors()[0].getMessage())); }
        System.assert(false, 'OBS ' + String.join(o, ' ; '));
    }
    static void assign(Boolean c) {
        List<String> o = new List<String>(); Database.DMLOptions d = new Database.DMLOptions(); d.assignmentRuleHeader.useDefaultRule = true;
        for (String t : new List<String>{ 'alphaword', 'AlphaWord', 'ALPHAWORD', 'x bravo x', 'x BRAVO x', 'charlie x', 'CHARLIE x', 'x alphaword', 'none' }) {
            SObject r = c ? (SObject) new Case(Subject = t) : new Lead(LastName = 'l', Company = t); r.setOptions(d); insert r; Id i = r.Id; Id w = (Id) Database.query('SELECT OwnerId FROM ' + r.getSObjectType() + ' WHERE Id = :i')[0].get('OwnerId'); List<Group> g = [SELECT DeveloperName FROM Group WHERE Id = :w]; o.add(t + ': ' + (g.isEmpty() ? (w == UserInfo.getUserId() ? 'the user' : 'other user') : g[0].DeveloperName));
        }
        System.assert(false, 'OBS ' + String.join(o, ' ; '));
    }
    @IsTest static void assign_Case() { assign(true); }
    @IsTest static void assign_Lead() { assign(false); }
    @IsTest static void wr_equals() { go('wr_equals'); }
    @IsTest static void wr_contains() { go('wr_contains'); }
    @IsTest static void wr_starts() { go('wr_starts'); }
    @IsTest static void wr_notequal() { go('wr_notequal'); }
    @IsTest static void wr_notcontain() { go('wr_notcontain'); }
    @IsTest static void wr_fequals() { go('wr_fequals'); }
    @IsTest static void wr_fcontains() { go('wr_fcontains'); }
    @IsTest static void wr_fbegins() { go('wr_fbegins'); }
    @IsTest static void vr_equals() { go('vr_equals'); }
    @IsTest static void vr_contains() { go('vr_contains'); }
    @IsTest static void vr_begins() { go('vr_begins'); }
}
