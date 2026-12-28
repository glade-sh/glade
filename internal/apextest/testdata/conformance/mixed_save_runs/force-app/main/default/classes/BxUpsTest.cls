@IsTest private class BxUpsTest {
    static void run(String tag, String layout, Boolean all, String bad) {
        Bx_P__c sp0 = new Bx_P__c(Name = 'sp0'), sp1 = new Bx_P__c(Name = 'sp1');
        Account sa0 = new Account(Name = 'sa0'), sa1 = new Account(Name = 'sa1');
        insert new List<SObject>{ sp0, sp1 }; insert new List<SObject>{ sa0, sa1 };
        Map<String, SObject> m = new Map<String, SObject>{ 'sp0' => sp0, 'sp1' => sp1, 'sa0' => sa0, 'sa1' => sa1,
            'np0' => new Bx_P__c(Name = 'np0'), 'np1' => new Bx_P__c(Name = 'np1'), 'na0' => new Account(Name = 'na0'), 'na1' => new Account(Name = 'na1') };
        List<SObject> l = new List<SObject>();
        for (String k : layout.split(' ')) l.add(m.get(k));
        System.Savepoint s = Database.setSavepoint();
        Bx.clearBad(); if (bad != null) Bx.badB.add(bad);
        Bx.events.clear(); Bx.off = false; String r = '';
        try {
            List<String> texts = new List<String>();
            for (Database.UpsertResult u : Database.upsert(l, all)) texts.add(u.isSuccess() ? (u.isCreated() ? 'new' : 'ok') : String.valueOf(u.getErrors()[0].getStatusCode()));
            r = ' = ' + String.join(texts, ' ');
        } catch (Exception e) { r = Bx.failure(e); }
        Bx.off = true; Bx.clearBad(); Database.rollback(s);
        Bx.out.add(tag + (all ? '' : ' part') + ': ' + String.join(Bx.events, ' ') + r);
        delete new List<SObject>{ sp0, sp1 }; delete new List<SObject>{ sa0, sa1 };
    }
    @IsTest static void mixed() {
        run('alternate', 'np0 sp0 na0 sa0 np1 sp1', true, null);
        run('alternate', 'np0 sp0 na0 sa0 np1 sp1', false, null);
        run('stored first', 'sa0 sp0 na0 np0 sa1 sp1', true, null);
        run('pairs', 'sp0 np0 np1 sp1 na0 sa0', false, null);
        run('refused', 'np0 sp0 na0 sa0 np1 sp1', true, 'sa0');
        run('refused', 'np0 sp0 na0 sa0 np1 sp1', false, 'sa0');
        Bx.done();
    }
}
