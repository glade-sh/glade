@IsTest
private class AuraOverloads {
    // G-54-55-01/07: overloads aren't allowed on @AuraEnabled methods
    // from 55.0.
    @AuraEnabled
    public static String ping(String s) { return 'str:' + s; }
    @AuraEnabled
    public static String ping(Integer i) { return 'int:' + i; }
    @IsTest
    static void probe() {
        System.assert(false, 'AURA_OB_OBS|ping=' + ping('x'));
    }
}
