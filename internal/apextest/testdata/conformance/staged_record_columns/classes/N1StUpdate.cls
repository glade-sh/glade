@IsTest private class N1StUpdate {
    @IsTest static void observe() {
        if (N1StH.absent()) System.assert(false, 'OBS|absent');
        Account a = N1StH.parent(); SObject good = N1StH.row(a.Id, 'first'); good.put('SourceName', 'src'); good.put('AccountId', a.Id); N1StH.ins('good', good); String base = 'SELECT Id, Name, Payload, SourceName, AccountId FROM ExtlRecShrStagedRecord WHERE Id = \'' + good.Id + '\''; try { good.put('Payload', 'changed'); good.put('SourceName', null); update good; N1StH.q('updated', base); } catch (Exception e) { N1StH.out.add('update ! ' + N1StH.err(e)); }
        N1StH.done();
    }
}
