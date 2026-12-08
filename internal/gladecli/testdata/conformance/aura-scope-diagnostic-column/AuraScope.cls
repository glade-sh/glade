@IsTest
private class AuraScope {
    // G-54-55-05: the scope='global' cache-scope annotation from 55.0.
    @AuraEnabled(cacheable=true scope='global')
    public static String scoped() { return 'SCOPED'; }
    @IsTest
    static void probe() {
        System.assert(false, 'AURA_SCOPE_OBS|' + scoped());
    }
}
