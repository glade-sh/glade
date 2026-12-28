@IsTest private class ShadowedFieldTest {
    static void verify(String name, String local) {
        Account row = new Account(Name = name);
        insert row;
        Account saved = [SELECT Description, Phone, Site FROM Account WHERE Id = :row.Id];
        System.assertEquals('outer', saved.Description);
        System.assertEquals(local, saved.Phone);
        System.assertEquals('outer', saved.Site);
    }
    @IsTest static void sameType() { verify('same', 'inner'); }
    @IsTest static void differentType() { verify('typed', '7'); }
    @IsTest static void inLoop() { verify('loop', 'iteration'); }
}
