@IsTest private class N1UraE {
    @IsTest static void observe() {
        List<String> out = new List<String>();
        { List<Id> ids = N1UraH.accounts(200); out.add(N1UraH.report('n200', ids, N1UraH.ask(ids))); }
        System.assert(false, 'OBS|' + String.join(out, ' ; '));
    }
}
