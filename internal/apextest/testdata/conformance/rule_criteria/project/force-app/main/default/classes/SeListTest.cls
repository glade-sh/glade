@IsTest private class SeListTest {
    static void go(String k) { List<String> o = new List<String>(); for (String t : new List<String>{ 'Closed', 'closed', 'OPEN', 'Reopened', 'Open,Closed', 'other', null }) { SeCase__c r = new SeCase__c(Name = 'r', Kind__c = k, Txt__c = t); insert r; o.add((t == null ? 'null' : t) + ': ' + ([SELECT Hit__c FROM SeCase__c WHERE Id = :r.Id].Hit__c == null ? 'no' : 'FIRED')); } System.assert(false, 'OBS ' + String.join(o, ' ; ')); }
    @IsTest static void wr_leq() { go('wr_leq'); }
    @IsTest static void wr_lne() { go('wr_lne'); }
    @IsTest static void wr_lco() { go('wr_lco'); }
    @IsTest static void wr_lsw() { go('wr_lsw'); }
    @IsTest static void wr_lsp() { go('wr_lsp'); }
    @IsTest static void wr_lnc() { go('wr_lnc'); }
}
