@IsTest private class PIWOnlyTest {
    @IsTest static void probe() {
        List<String> out = new List<String>();
        for (String objectName : new List<String>{'Profile', 'ApexClass', 'ApexTrigger', 'RecordType', 'Organization', 'ApexLog', 'UserLicense'}) {
            out.add(objectName + '{' + PIProbe.observe(new List<SObject>{PIProbe.blank(objectName), PIProbe.blank(objectName)}, 'default') + '}');
        }
        System.assert(false, 'OBS|' + String.join(out, ''));
    }
}