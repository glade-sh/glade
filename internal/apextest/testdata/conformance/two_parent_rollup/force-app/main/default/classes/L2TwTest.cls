@IsTest
private class L2TwTest {
    static List<String> out = new List<String>();
    @TestSetup static void access() {
        User me = new User(Id = UserInfo.getUserId());
        System.runAs(me) { insert new PermissionSetAssignment(AssigneeId = me.Id, PermissionSetId = [SELECT Id FROM PermissionSet WHERE Name = 'L2Tw'].Id); }
    }
    static L2TwRev__c rev;
    // p has the rows a 4 and b 6, and z 2 in the bin; q has c 5; all are rows of o.
    static void fresh(String how) {
        L2TwLog.off = true;
        L2TwLog.t = new L2TwTop__c(Name = 't'); insert L2TwLog.t;
        L2TwLog.a = new List<L2TwA__c>{new L2TwA__c(Name = 'p', Top__c = L2TwLog.t.Id, Limit__c = 20), new L2TwA__c(Name = 'q', Top__c = L2TwLog.t.Id, Limit__c = 20)}; insert L2TwLog.a;
        L2TwLog.b = new L2TwB__c(Name = 'o', Limit__c = 20); insert L2TwLog.b;
        List<L2TwRow__c> l = new List<L2TwRow__c>{L2TwLog.row('a', 4, 0), L2TwLog.row('b', 6, 0), L2TwLog.row('c', 5, 1), L2TwLog.row('z', 2, 0)};
        if (how.startsWith('less')) l.add(L2TwLog.row('d', 14, 0));
        insert l;
        L2TwLog.rs = new Map<String, L2TwRow__c>();
        for (L2TwRow__c r : l) L2TwLog.rs.put(r.Name, r);
        delete l[3];
        rev = new L2TwRev__c(Name = 'v', Amount__c = 1, A__c = L2TwLog.a[0].Id, B__c = L2TwLog.b.Id); insert rev;
        L2TwLog.off = false;
    }
    static void outer(String how) {
        if (how == 'insert') insert L2TwLog.row('n', 7, 0);
        if (how == 'insertq') insert L2TwLog.row('n', 7, 1);
        if (how == 'insert2') insert new List<L2TwRow__c>{L2TwLog.row('n', 7, 1), L2TwLog.row('m', 9, 0)};
        // The first row changes only the counts, the second the totals too.
        if (how == 'blank') insert new List<L2TwRow__c>{L2TwLog.row('n', null, 0), L2TwLog.row('m', 7, 0)};
        if (how == 'blankUpdate') update new List<L2TwRow__c>{L2TwLog.old('c', 5), L2TwLog.old('a', 9)};
        if (how == 'big') insert L2TwLog.row('n', 15, 0);
        if (how == 'update') update L2TwLog.old('a', 9);
        if (how == 'lessUpdate') update L2TwLog.old('b', 1);
        if (how == 'delete') delete new L2TwRow__c(Id = L2TwLog.rs.get('a').Id);
        if (how == 'lessDelete') delete new L2TwRow__c(Id = L2TwLog.rs.get('b').Id);
        if (how == 'undelete') undelete new L2TwRow__c(Id = L2TwLog.rs.get('z').Id);
        if (how == 'upsert') upsert new List<L2TwRow__c>{L2TwLog.old('a', 9), L2TwLog.row('n', 7, 0)};
        if (how == 'revInsert') insert new L2TwRev__c(Name = 'n', Amount__c = 7, A__c = L2TwLog.a[0].Id, B__c = L2TwLog.b.Id);
        if (how == 'revUpdate') update new L2TwRev__c(Id = rev.Id, Amount__c = 5);
        if (how == 'revDelete') delete new L2TwRev__c(Id = rev.Id);
    }
    static void go(String guard, String outers, List<String> plans) {
        System.runAs(new User(Id = UserInfo.getUserId())) {
            for (String how : outers.split(' ')) for (String plan : plans) {
                fresh(how);
                L2TwLog.events = new List<String>(); L2TwLog.guard = guard; L2TwLog.plan = plan == '' ? new List<String>() : plan.split(',');
                String result = '';
                try { outer(how); } catch (DmlException e) { result = ' REFUSED ' + e.getMessage().replaceAll('[a-zA-Z0-9]{15,18}', '<id>').left(230); }
                L2TwLog.off = true;
                out.add(how + ' ' + plan + '=' + String.join(L2TwLog.events, ', ') + ' = ' + L2TwLog.stored() + ' stamps ' + [SELECT Stamp__c FROM L2TwA__c WHERE Id = :L2TwLog.a[0].Id].Stamp__c + ' ' + [SELECT Stamp__c FROM L2TwB__c WHERE Id = :L2TwLog.b.Id].Stamp__c + (L2TwLog.plan.isEmpty() ? '' : ' left ' + L2TwLog.plan) + result);
            }
        }
        System.assert(false, String.join(out, '\n'));
    }
    // The order of the objects' key prefixes, for the order of their triggers.
    @IsTest static void prefixes() {
        String a = L2TwA__c.SObjectType.getDescribe().getKeyPrefix(), b = L2TwB__c.SObjectType.getDescribe().getKeyPrefix(), t = L2TwTop__c.SObjectType.getDescribe().getKeyPrefix();
        System.assert(false, 'prefixes =' + (a < b ? 'A before B' : 'B before A') + ', ' + (t < a ? 'T before A' : 'A before T'));
    }
    @IsTest static void plainSave() { go('', 'insert update', new List<String>{''}); }
    @IsTest static void plainGone() { go('', 'delete undelete', new List<String>{''}); }
    @IsTest static void plainUpsert() { go('', 'upsert', new List<String>{''}); }
    @IsTest static void plainRev() { go('', 'revInsert revUpdate revDelete', new List<String>{''}); }
    @IsTest static void rowsOfTwo() { go('', 'insertq', new List<String>{''}); }
    @IsTest static void rowsOfBoth() { go('', 'insert2', new List<String>{''}); }
    @IsTest static void rowsBlankFirst() { go('', 'blank blankUpdate', new List<String>{''}); }
    @IsTest static void leftSaved() { go('AB', 'lessUpdate lessDelete', new List<String>{''}); }
    @IsTest static void leftSavedAfter() { go('AA', 'lessUpdate lessDelete', new List<String>{''}); }
    @IsTest static void leftRefused() { go('AB', 'big', new List<String>{''}); }
    @IsTest static void leftRefusedAfter() { go('AA', 'big', new List<String>{''}); }
    @IsTest static void childInsertInsert() { go('', 'insert', new List<String>{'I:insert'}); }
    @IsTest static void childInsertUpdate() { go('', 'insert', new List<String>{'I:update'}); }
    @IsTest static void childInsertDeleteInsertq() { go('', 'insert', new List<String>{'I:delete', 'I:insertq'}); }
    @IsTest static void childInsertRev() { go('', 'insert', new List<String>{'I:rev'}); }
    @IsTest static void childInsertNoteA() { go('', 'insert', new List<String>{'I:noteA'}); }
    @IsTest static void childInsertNoteB() { go('', 'insert', new List<String>{'I:noteB'}); }
    @IsTest static void childInsertNoteT() { go('', 'insert', new List<String>{'I:noteT'}); }
    @IsTest static void childInsertRuleARuleB() { go('', 'insert', new List<String>{'I:ruleA', 'I:ruleB'}); }
    @IsTest static void inABInsertNote() { go('', 'insert', new List<String>{'AB:noteB', 'AB:noteT'}); }
    @IsTest static void inABInsertRule() { go('', 'insert', new List<String>{'AB:ruleB'}); }
    @IsTest static void inAAInsertNote() { go('', 'insert', new List<String>{'AA:noteB', 'AA:noteT'}); }
    @IsTest static void inAAInsertRule() { go('', 'insert', new List<String>{'AA:ruleB'}); }
    @IsTest static void inBBInsertNote() { go('', 'insert', new List<String>{'BB:noteA', 'BB:noteT'}); }
    @IsTest static void inBBInsertRule() { go('', 'insert', new List<String>{'BB:ruleA'}); }
    @IsTest static void inBAInsertNote() { go('', 'insert', new List<String>{'BA:noteA', 'BA:noteT'}); }
    @IsTest static void inBAInsertRule() { go('', 'insert', new List<String>{'BA:ruleA'}); }
    @IsTest static void inAAInsertInsert() { go('', 'insert', new List<String>{'AA:insert'}); }
    @IsTest static void inAAInsertUpdate() { go('', 'insert', new List<String>{'AA:update'}); }
    @IsTest static void inBAInsertInsert() { go('', 'insert', new List<String>{'BA:insert'}); }
    @IsTest static void inBAInsertUpdate() { go('', 'insert', new List<String>{'BA:update'}); }
    @IsTest static void childUpdateInsert() { go('', 'update', new List<String>{'U:insert'}); }
    @IsTest static void childUpdateUpdate() { go('', 'update', new List<String>{'U:update'}); }
    @IsTest static void childUpdateDeleteInsertq() { go('', 'update', new List<String>{'U:delete', 'U:insertq'}); }
    @IsTest static void childUpdateRev() { go('', 'update', new List<String>{'U:rev'}); }
    @IsTest static void childUpdateNoteA() { go('', 'update', new List<String>{'U:noteA'}); }
    @IsTest static void childUpdateNoteB() { go('', 'update', new List<String>{'U:noteB'}); }
    @IsTest static void childUpdateNoteT() { go('', 'update', new List<String>{'U:noteT'}); }
    @IsTest static void childUpdateRuleARuleB() { go('', 'update', new List<String>{'U:ruleA', 'U:ruleB'}); }
    @IsTest static void childDeleteInsert() { go('', 'delete', new List<String>{'D:insert'}); }
    @IsTest static void childDeleteUpdate() { go('', 'delete', new List<String>{'D:update'}); }
    @IsTest static void childDeleteDeleteInsertq() { go('', 'delete', new List<String>{'D:delete', 'D:insertq'}); }
    @IsTest static void childDeleteRev() { go('', 'delete', new List<String>{'D:rev'}); }
    @IsTest static void childDeleteNoteA() { go('', 'delete', new List<String>{'D:noteA'}); }
    @IsTest static void childDeleteNoteB() { go('', 'delete', new List<String>{'D:noteB'}); }
    @IsTest static void childDeleteNoteT() { go('', 'delete', new List<String>{'D:noteT'}); }
    @IsTest static void childDeleteRuleARuleB() { go('', 'delete', new List<String>{'D:ruleA', 'D:ruleB'}); }
    @IsTest static void inABDeleteNote() { go('', 'delete', new List<String>{'AB:noteB', 'AB:noteT'}); }
    @IsTest static void inABDeleteRule() { go('', 'delete', new List<String>{'AB:ruleB'}); }
    @IsTest static void inAADeleteNote() { go('', 'delete', new List<String>{'AA:noteB', 'AA:noteT'}); }
    @IsTest static void inAADeleteRule() { go('', 'delete', new List<String>{'AA:ruleB'}); }
    @IsTest static void inBBDeleteNote() { go('', 'delete', new List<String>{'BB:noteA', 'BB:noteT'}); }
    @IsTest static void inBBDeleteRule() { go('', 'delete', new List<String>{'BB:ruleA'}); }
    @IsTest static void inBADeleteNote() { go('', 'delete', new List<String>{'BA:noteA', 'BA:noteT'}); }
    @IsTest static void inBADeleteRule() { go('', 'delete', new List<String>{'BA:ruleA'}); }
    @IsTest static void inAADeleteInsert() { go('', 'delete', new List<String>{'AA:insert'}); }
    @IsTest static void inAADeleteUpdate() { go('', 'delete', new List<String>{'AA:update'}); }
    @IsTest static void inBADeleteInsert() { go('', 'delete', new List<String>{'BA:insert'}); }
    @IsTest static void inBADeleteUpdate() { go('', 'delete', new List<String>{'BA:update'}); }
    @IsTest static void childUndeleteInsert() { go('', 'undelete', new List<String>{'N:insert'}); }
    @IsTest static void childUndeleteUpdate() { go('', 'undelete', new List<String>{'N:update'}); }
    @IsTest static void childUndeleteDeleteInsertq() { go('', 'undelete', new List<String>{'N:delete', 'N:insertq'}); }
    @IsTest static void childUndeleteRev() { go('', 'undelete', new List<String>{'N:rev'}); }
    @IsTest static void childUndeleteNoteA() { go('', 'undelete', new List<String>{'N:noteA'}); }
    @IsTest static void childUndeleteNoteB() { go('', 'undelete', new List<String>{'N:noteB'}); }
    @IsTest static void childUndeleteNoteT() { go('', 'undelete', new List<String>{'N:noteT'}); }
    @IsTest static void childUndeleteRuleARuleB() { go('', 'undelete', new List<String>{'N:ruleA', 'N:ruleB'}); }
    @IsTest static void childUpsertInsert() { go('', 'upsert', new List<String>{'I:insert'}); }
    @IsTest static void childUpsertUpdate() { go('', 'upsert', new List<String>{'I:update'}); }
    @IsTest static void childUpsertDelete() { go('', 'upsert', new List<String>{'I:delete'}); }
    @IsTest static void childUpsertInsertq() { go('', 'upsert', new List<String>{'I:insertq'}); }
    @IsTest static void childUpsertRev() { go('', 'upsert', new List<String>{'I:rev'}); }
    @IsTest static void childUpsertNoteA() { go('', 'upsert', new List<String>{'I:noteA'}); }
    @IsTest static void childUpsertNoteB() { go('', 'upsert', new List<String>{'I:noteB'}); }
    @IsTest static void childUpsertNoteT() { go('', 'upsert', new List<String>{'I:noteT'}); }
    @IsTest static void childUpsertRuleA() { go('', 'upsert', new List<String>{'I:ruleA'}); }
    @IsTest static void childUpsertRuleB() { go('', 'upsert', new List<String>{'I:ruleB'}); }
    @IsTest static void inAAInsertInsertq() { go('', 'insert', new List<String>{'AA:insertq'}); }
    @IsTest static void inAAInsertRev() { go('', 'insert', new List<String>{'AA:rev'}); }
    @IsTest static void inAAInsertDelete() { go('', 'insert', new List<String>{'AA:delete'}); }
    @IsTest static void inTAUpdate() { go('', 'insert', new List<String>{'TA:update'}); }
    @IsTest static void inTADelete() { go('', 'insert', new List<String>{'TA:delete'}); }
    @IsTest static void inBARevInsertInsert() { go('', 'revInsert', new List<String>{'BA:insert'}); }
    @IsTest static void inBARevInsertInsertq() { go('', 'revInsert', new List<String>{'BA:insertq'}); }
    @IsTest static void inAARevInsertInsert() { go('', 'revInsert', new List<String>{'AA:insert'}); }
    @IsTest static void inAARevInsertInsertq() { go('', 'revInsert', new List<String>{'AA:insertq'}); }
    @IsTest static void inAAUpdateInsert() { go('', 'update', new List<String>{'AA:insert'}); }
    @IsTest static void inBAUpdateInsert() { go('', 'update', new List<String>{'BA:insert'}); }
    @IsTest static void inAAUndeleteInsert() { go('', 'undelete', new List<String>{'AA:insert'}); }
    @IsTest static void inBAUndeleteInsert() { go('', 'undelete', new List<String>{'BA:insert'}); }
    @IsTest static void inAAUpsertInsert() { go('', 'upsert', new List<String>{'AA:insert'}); }
    @IsTest static void inTAInsert() { go('', 'insert', new List<String>{'TA:insert'}); }
    @IsTest static void inTANote() { go('', 'insert', new List<String>{'TA:noteA', 'TA:noteB'}); }
}
