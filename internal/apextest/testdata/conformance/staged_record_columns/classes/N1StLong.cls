@IsTest private class N1StLong {
    @IsTest static void observe() {
        if (N1StH.absent()) System.assert(false, 'OBS|absent');
        Account a = N1StH.parent(); SObject b = N1StH.row(a.Id, 'p'); b.put('SourceName', 'x'.repeat(256)); N1StH.ins('longSource', b);
        N1StH.done();
    }
}
