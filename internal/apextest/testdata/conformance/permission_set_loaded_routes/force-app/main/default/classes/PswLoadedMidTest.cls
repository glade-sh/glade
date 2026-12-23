@IsTest private class PswLoadedMidTest {
    static Map<String, String> expected = new Map<String, String>{'loadedValues' => 'psa.IsRevoked=false,psa.IsActive=false,psg.HasActivationRequired=false,psg.Language=en_US,psg.Status=Updated|insert=ok'};
    static void check(String k, String got) { System.debug('OBS|' + k + '|' + got); System.assertEquals(expected.get(k), got, k); }
    @IsTest static void loadedValues() {
        String g = PswUtil.rows(Database.insert(new List<SObject>{PswUtil.loadedGroup('V')}, false));
        check('loadedValues', PswUtil.loadedValues() + '|insert=' + g);
    }
}
