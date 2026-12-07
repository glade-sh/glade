@IsTest private class PIWholeListTest {
    @IsTest static void probe() {
        List<SObject> rows = new List<SObject>{PIProbe.blank('ChatterExtension'), new Account(Name = 'PI whole'), PIProbe.blank('Profile')};
        String first = PIProbe.observe(rows, 'default');
        String second = PIProbe.observe(new List<SObject>{new Account(Name = 'PI whole'), PIProbe.blank('Profile')}, 'default');
        System.assert(false, 'OBS|' + 'first{' + first + '}second{' + second + '}saved=' + [SELECT COUNT() FROM Account WHERE Name = 'PI whole']);
    }
}