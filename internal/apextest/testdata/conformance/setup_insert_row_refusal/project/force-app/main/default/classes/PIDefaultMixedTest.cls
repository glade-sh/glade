@IsTest private class PIDefaultMixedTest {
    @IsTest static void probe() {
        List<SObject> rows = new List<SObject>{new AuthProvider(ExecutionUserId = UserInfo.getUserId()), new Account(Name = 'PI mixed'), new Account(), PIProbe.blank('EmailServicesFunction'), new Account(Name = 'PI mixed'), PIProbe.blank('ChatterExtension')};
        String first = PIProbe.observe(rows, 'default');
        System.assert(false, 'OBS|' + 'first{' + first + '}saved=' + [SELECT COUNT() FROM Account WHERE Name = 'PI mixed']);
    }
}