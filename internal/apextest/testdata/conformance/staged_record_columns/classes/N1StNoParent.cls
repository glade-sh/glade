@IsTest private class N1StNoParent {
    @IsTest static void observe() {
        if (N1StH.absent()) System.assert(false, 'OBS|absent');
        N1StH.ins('noParent', N1StH.row(null, 'p'));
        N1StH.done();
    }
}
