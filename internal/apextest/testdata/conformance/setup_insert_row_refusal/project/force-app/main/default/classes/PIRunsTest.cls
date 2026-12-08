@IsTest private class PIRunsTest {
    @IsTest static void probe() {
        String refused = PIProbe.observe(new List<SObject>{new Account(Name = 'PI run'), new Account(Name = 'PI run'), PIProbe.blank('ChatterExtension'), new Account(Name = 'PI run'), PIProbe.blank('Profile'), new Account(Name = 'PI run'), new Account(Name = 'PI run')}, 'default');
        String ordinary = PIProbe.observe(new List<SObject>{new Account(Name = 'PI run'), new Contact(LastName = 'PI run'), new Account(Name = 'PI run'), new Account(Name = 'PI run')}, 'default');
        String invalid = PIProbe.observe(new List<SObject>{new Account(Name = 'PI run'), new Account(), new Account(Name = 'PI run')}, 'default');
        System.assert(false, 'OBS|' + 'refused{' + refused + '}ordinary{' + ordinary + '}invalid{' + invalid + '}');
    }
}