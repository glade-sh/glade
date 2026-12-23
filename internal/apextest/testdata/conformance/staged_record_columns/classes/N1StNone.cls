@IsTest private class N1StNone {
    @IsTest static void observe() {
        if (N1StH.absent()) System.assert(false, 'OBS|absent');
        N1StH.ins('none', N1StH.row(null, null));
        N1StH.done();
    }
}
