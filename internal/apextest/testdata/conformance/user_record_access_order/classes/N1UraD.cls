@IsTest private class N1UraD {
    @IsTest static void observe() {
        List<String> out = new List<String>();
        { List<Id> ids = N1UraH.accounts(97); out.add(N1UraH.report('n97', ids, N1UraH.ask(ids))); }
        { List<Id> ids = N1UraH.accounts(150); out.add(N1UraH.report('n150', ids, N1UraH.ask(ids))); }
        System.assert(false, 'OBS|' + String.join(out, ' ; '));
    }
}
