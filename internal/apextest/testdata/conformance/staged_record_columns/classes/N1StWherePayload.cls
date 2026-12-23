@IsTest private class N1StWherePayload {
    @IsTest static void observe() {
        if (N1StH.absent()) System.assert(false, 'OBS|absent');
        Account a = N1StH.parent(); SObject good = N1StH.row(a.Id, 'first'); good.put('SourceName', 'src'); good.put('AccountId', a.Id); N1StH.ins('good', good); String base = 'SELECT Id, Name, Payload, SourceName, AccountId FROM ExtlRecShrStagedRecord WHERE Id = \'' + good.Id + '\''; N1StH.q('wherePayload', base + ' AND Payload = \'first\'');
        N1StH.done();
    }
}
