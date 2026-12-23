@IsTest private class N1UraB {
    @IsTest static void observe() {
        List<String> out = new List<String>();
        { List<Id> ids = N1UraH.accounts(13); out.add(N1UraH.report('n13', ids, N1UraH.ask(ids))); }
        { List<Id> ids = N1UraH.accounts(16); out.add(N1UraH.report('n16', ids, N1UraH.ask(ids))); }
        { List<Id> ids = N1UraH.accounts(24); out.add(N1UraH.report('n24', ids, N1UraH.ask(ids))); }
        System.assert(false, 'OBS|' + String.join(out, ' ; '));
    }
}
