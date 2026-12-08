public without sharing class EvStmt implements EvRun {
    public String run(String what) {
        try {
            List<Probe__c> seeds = [SELECT Id FROM Probe__c LIMIT 1];
            Id pid = seeds[0].Id;
            if (what == 'stInsertName') { insert as user new Probe__c(Name = 'u'); return 'ok'; }
            if (what == 'stInsertVal') { insert as user new Probe__c(Name = 'u', Val__c = 'x'); return 'ok'; }
            if (what == 'stInsertNum') { insert as user new Probe__c(Name = 'u', Num__c = 1); return 'ok'; }
            if (what == 'stInsertChk') { insert as user new Probe__c(Name = 'u', Chk__c = true); return 'ok'; }
            if (what == 'stInsertDt') { insert as user new Probe__c(Name = 'u', Dt__c = Date.today()); return 'ok'; }
            if (what == 'stInsertGr') { insert as user new Probe__c(Name = 'u', Gr__c = 'x'); return 'ok'; }
            if (what == 'stInsertAccount') { insert as user new Account(Name = 'u'); return 'ok'; }
            if (what == 'stUpdateName') { update as user new Probe__c(Id = pid, Name = 'n2'); return 'ok'; }
            if (what == 'stUpdateVal') { update as user new Probe__c(Id = pid, Val__c = 'y'); return 'ok'; }
            if (what == 'stUpdateNum') { update as user new Probe__c(Id = pid, Num__c = 2); return 'ok'; }
            if (what == 'stUpdateGr') { update as user new Probe__c(Id = pid, Gr__c = 'y'); return 'ok'; }
            if (what == 'stBulkVal') { insert as user new List<Probe__c>{new Probe__c(Name = 'b1', Val__c = 'x'), new Probe__c(Name = 'b2')}; return 'ok'; }
        } catch (Exception e) {
            return e.getTypeName() + '|' + e.getMessage();
        }
        return 'none';
    }
}
