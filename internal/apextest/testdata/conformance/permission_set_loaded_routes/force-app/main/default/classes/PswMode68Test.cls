@IsTest private class PswMode68Test {
    static Map<String, String> expected = new Map<String, String>{'accessModes' => 'name.user=FIELD_INTEGRITY_EXCEPTION:Name:API Name: The Permission Set API Name ca|name.sys=FIELD_INTEGRITY_EXCEPTION:Name:API Name: The Permission Set API Name ca|psg.user=CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY:Status:Operation failed due to fields being ina|psg.sys=ok'};
    static void check(String k, String got) { System.debug('OBS|' + k + '|' + got); System.assertEquals(expected.get(k), got, k); }
    @IsTest static void accessModes() {
        String u = PswUtil.rows(Database.insert(new List<PermissionSet>{new PermissionSet(Name = 'zz user probe', Label = 'PswUser')}, false, AccessLevel.USER_MODE));
        String s = PswUtil.rows(Database.insert(new List<PermissionSet>{new PermissionSet(Name = 'zz sys probe', Label = 'PswSys')}, false, AccessLevel.SYSTEM_MODE));
        String gu = PswUtil.rows(Database.insert(new List<SObject>{PswUtil.loadedGroup('U')}, false, AccessLevel.USER_MODE));
        String gs = PswUtil.rows(Database.insert(new List<SObject>{PswUtil.loadedGroup('S')}, false, AccessLevel.SYSTEM_MODE));
        check('accessModes', 'name.user=' + u + '|name.sys=' + s + '|psg.user=' + gu + '|psg.sys=' + gs);
    }
}
