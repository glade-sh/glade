@IsTest private class N1StSpace {
    @IsTest static void observe() {
        if (N1StH.absent()) System.assert(false, 'OBS|absent');
        Account a = N1StH.parent(); N1StH.ins('spacePayload', N1StH.row(a.Id, '  '));
        N1StH.done();
    }
}
