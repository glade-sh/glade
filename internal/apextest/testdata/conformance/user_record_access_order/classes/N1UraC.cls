@IsTest private class N1UraC {
    @IsTest static void observe() {
        List<String> out = new List<String>();
        { List<Id> ids = N1UraH.accounts(25); out.add(N1UraH.report('n25', ids, N1UraH.ask(ids))); }
        { List<Id> ids = N1UraH.accounts(48); out.add(N1UraH.report('n48', ids, N1UraH.ask(ids))); }
        { List<Id> ids = N1UraH.accounts(49); out.add(N1UraH.report('n49', ids, N1UraH.ask(ids))); }
        System.assert(false, 'OBS|' + String.join(out, ' ; '));
    }
}
