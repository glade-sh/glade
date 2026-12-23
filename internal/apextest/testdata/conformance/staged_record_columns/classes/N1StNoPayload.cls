@IsTest private class N1StNoPayload {
    @IsTest static void observe() {
        if (N1StH.absent()) System.assert(false, 'OBS|absent');
        Account a = N1StH.parent(); N1StH.ins('noPayload', N1StH.row(a.Id, null));
        N1StH.done();
    }
}
