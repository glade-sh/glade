@IsTest private class PIUserWTest {
    @IsTest static void probe() {
        String first = PIProbe.observe(new List<SObject>{new Account(Name = 'PI userw'), PIProbe.blank('Profile')}, 'user');
        String second = PIProbe.observe(new List<SObject>{PIProbe.blank('ChatterExtension'), PIProbe.blank('ChatterExtension')}, 'user');
        System.assert(false, 'OBS|' + 'first{' + first + '}second{' + second + '}');
    }
}