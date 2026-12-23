@IsTest private class N1UraA {
    @IsTest static void observe() {
        List<String> out = new List<String>();
        { List<Id> ids = N1UraH.accounts(2); out.add(N1UraH.report('n2', ids, N1UraH.ask(ids))); }
        { List<Id> ids = N1UraH.accounts(3); out.add(N1UraH.report('n3', ids, N1UraH.ask(ids))); }
        { List<Id> ids = N1UraH.accounts(5); out.add(N1UraH.report('n5', ids, N1UraH.ask(ids))); }
        { List<Id> ids = N1UraH.accounts(8); out.add(N1UraH.report('n8', ids, N1UraH.ask(ids))); }
        { List<Id> ids = N1UraH.accounts(12); out.add(N1UraH.report('n12', ids, N1UraH.ask(ids))); }
        System.assert(false, 'OBS|' + String.join(out, ' ; '));
    }
}
