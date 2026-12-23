@IsTest private class N1StQuery {
    @IsTest static void observe() {
        if (N1StH.absent()) System.assert(false, 'OBS|absent');
        Account a = N1StH.parent(); SObject good = N1StH.row(a.Id, 'first'); good.put('SourceName', 'src'); good.put('AccountId', a.Id); N1StH.ins('good', good); String base = 'SELECT Id, Name, Payload, SourceName, AccountId FROM ExtlRecShrStagedRecord WHERE Id = \'' + good.Id + '\''; N1StH.q('query', base); SObject plain = N1StH.row(a.Id, 'second'); N1StH.ins('plain', plain); N1StH.q('plain', base.replace(String.valueOf(good.Id), String.valueOf(plain.Id)));
        N1StH.done();
    }
}
