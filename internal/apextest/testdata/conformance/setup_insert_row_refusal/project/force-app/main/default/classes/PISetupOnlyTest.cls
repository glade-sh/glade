@IsTest private class PISetupOnlyTest {
    @IsTest static void probe() {
        List<SObject> rows = new List<SObject>{PIProbe.blank('ChatterExtension'), PIProbe.blank('EmailServicesFunction'), new AuthProvider(ExecutionUserId = UserInfo.getUserId())};
        String first = PIProbe.observe(rows, 'default');
        String second = PIProbe.observe(new List<SObject>{PIProbe.blank('ChatterExtension'), PIProbe.blank('ChatterExtension')}, 'default');
        System.assert(false, 'OBS|' + 'first{' + first + '}second{' + second + '}');
    }
}