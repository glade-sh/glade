global class AcctProbe67 {
    // Package-resident probes for a packaged custom field on a STANDARD
    // object (Account.Collide__c) when the subscriber holds a local twin.
    global static Integer countUnset(String val) {
        return Database.countQueryWithBinds(
            'SELECT COUNT() FROM Account WHERE Collide__c = :val',
            new Map<String, Object>{'val' => val}, AccessLevel.SYSTEM_MODE);
    }
    global static Integer countStaticUnset(String val) {
        return [SELECT COUNT() FROM Account WHERE Collide__c = :val];
    }
    global static Integer countQualified(String val) {
        return Database.countQueryWithBinds(
            'SELECT COUNT() FROM Account WHERE gladens004__Collide__c = :val',
            new Map<String, Object>{'val' => val}, AccessLevel.SYSTEM_MODE);
    }
    global static Integer countExplicit(Boolean enableNs, String val) {
        Database.QueryOptions opts = Database.QueryOptions.builder()
            .withExplicitNamespace(enableNs).build();
        return Database.countQueryWithBinds(
            'SELECT COUNT() FROM Account WHERE Collide__c = :val SET OPTIONS :opts',
            new Map<String, Object>{'val' => val, 'opts' => opts}, AccessLevel.SYSTEM_MODE);
    }
    global static Integer countExplicitQualified(Boolean enableNs, String val) {
        Database.QueryOptions opts = Database.QueryOptions.builder()
            .withExplicitNamespace(enableNs).build();
        return Database.countQueryWithBinds(
            'SELECT COUNT() FROM Account WHERE gladens004__Collide__c = :val SET OPTIONS :opts',
            new Map<String, Object>{'val' => val, 'opts' => opts}, AccessLevel.SYSTEM_MODE);
    }
}
