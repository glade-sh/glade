@IsTest private class PIGovernorTest {
    @IsTest static void probe() {
        List<SObject> rows = new List<SObject>{new Account(Name = 'PI gov')};
        for (Integer i = 0; i < 150; i++) { rows.add(PIProbe.blank('ChatterExtension')); }
        Integer cpu = Limits.getCpuTime();
        String first = PIProbe.observe(rows, 'system');
        System.assert(false, 'OBS|' + 'first{' + first.replaceAll('(\\d+=false:false:true:false:CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY:DML not allowed on ChatterExtension,?)+', 'REFUSED') + '}');
    }
}