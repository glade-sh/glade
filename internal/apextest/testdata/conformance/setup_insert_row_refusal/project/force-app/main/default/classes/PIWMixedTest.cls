@IsTest private class PIWMixedTest {
    @IsTest static void probe() {
        List<String> out = new List<String>();
        for (String objectName : new List<String>{'Profile', 'ApexClass', 'ApexTrigger', 'RecordType', 'Organization', 'ApexLog', 'UserLicense'}) {
            out.add(objectName + '{' + PIProbe.observe(new List<SObject>{new Account(Name = 'PI wmixed'), PIProbe.blank(objectName)}, 'default') + '}');
        }
        System.assert(false, 'OBS|' + String.join(out, '') + 'saved=' + [SELECT COUNT() FROM Account WHERE Name = 'PI wmixed']);
    }
}