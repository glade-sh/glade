@IsTest private class PIUserModeTest {
    @IsTest static void probe() {
        List<SObject> rows = new List<SObject>{new Account(Name = 'PI user'), new AuthProvider(ExecutionUserId = UserInfo.getUserId())};
        String first = PIProbe.observe(rows, 'user');
        rows = new List<SObject>{new AuthProvider(ExecutionUserId = UserInfo.getUserId()), new Account(Name = 'PI user')};
        String second = PIProbe.observe(rows, 'user');
        String third = PIProbe.observe(new List<SObject>{PIProbe.blank('ChatterExtension'), new Account(Name = 'PI user')}, 'user');
        System.assert(false, 'OBS|' + 'first{' + first + '}second{' + second + '}third{' + third + '}saved=' + [SELECT COUNT() FROM Account WHERE Name = 'PI user']);
    }
}