@IsTest private class GladeMixedAuthProbe {
    @IsTest static void observe() {
        Account account = new Account(Name = 'Glade mixed AuthProvider probe');
        AuthProvider provider = new AuthProvider(ExecutionUserId = UserInfo.getUserId());
        List<String> observed = new List<String>();
        try {
            List<Database.SaveResult> results = Database.insert(new List<SObject>{account, provider}, false);
            for (Database.SaveResult row : results) {
                if (row.isSuccess()) {
                    observed.add('success:' + (row.getId() != null));
                } else {
                    Database.Error failure = row.getErrors()[0];
                    observed.add(failure.getStatusCode() + ':' + failure.getMessage());
                }
            }
        } catch (Exception e) {
            observed.add(e.getTypeName() + ':' + e.getMessage());
        }
        observed.add('account_id:' + (account.Id != null));
        observed.add('persisted:' + [SELECT COUNT() FROM Account WHERE Name = 'Glade mixed AuthProvider probe']);
        System.assert(false, 'OBS|' + JSON.serialize(observed));
    }
}
