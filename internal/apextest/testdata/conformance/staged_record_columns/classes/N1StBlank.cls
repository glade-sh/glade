@IsTest private class N1StBlank {
    @IsTest static void observe() {
        if (N1StH.absent()) System.assert(false, 'OBS|absent');
        Account a = N1StH.parent(); SObject b = N1StH.row(a.Id, null); b.put('Payload', ''); N1StH.ins('blankPayload', b);
        N1StH.done();
    }
}
