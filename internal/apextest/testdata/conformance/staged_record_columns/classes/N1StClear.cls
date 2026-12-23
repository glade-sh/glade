@IsTest private class N1StClear {
    @IsTest static void observe() {
        if (N1StH.absent()) System.assert(false, 'OBS|absent');
        Account a = N1StH.parent(); SObject good = N1StH.row(a.Id, 'first'); good.put('SourceName', 'src'); good.put('AccountId', a.Id); N1StH.ins('good', good); String base = 'SELECT Id, Name, Payload, SourceName, AccountId FROM ExtlRecShrStagedRecord WHERE Id = \'' + good.Id + '\''; try { SObject c = Schema.getGlobalDescribe().get(N1StH.T).newSObject(good.Id); c.put('Payload', null); update c; N1StH.q('cleared', base); } catch (Exception e) { N1StH.out.add('clear ! ' + N1StH.err(e)); }
        N1StH.done();
    }
}
