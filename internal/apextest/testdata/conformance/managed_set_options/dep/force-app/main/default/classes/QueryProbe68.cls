global class QueryProbe68 {
    // Package-resident OPTIONS query methods (wave-3 isolation split of the
    // former single QueryProbe.cls). Repaired for the native compile answers
    // of the first round-3 provider deploy: Apex admits no
    // new Database.QueryOptions() constructor and no direct property
    // assignment on it (native: "Constructor not defined:
    // [Database.QueryOptions].<Constructor>()", "Variable is not visible:
    // Database.QueryOptions.explicitNamespace"), so the options are built
    // with the documented builder, and the former parameter name "on" was a
    // reserved token natively ("Unexpected token 'on'") and is renamed here.
    global static Integer countCollisionExplicit(Boolean enableNs) {
        Database.QueryOptions opts = Database.QueryOptions.builder()
            .withExplicitNamespace(enableNs).build();
        return Database.countQueryWithBinds(
            'SELECT COUNT() FROM Collision__c WHERE Collide__c = :val SET OPTIONS :opts',
            new Map<String, Object>{'val' => 'pkg', 'opts' => opts},
            AccessLevel.SYSTEM_MODE);
    }

    global static Integer countSoloExplicit(Boolean enableNs) {
        Database.QueryOptions opts = Database.QueryOptions.builder()
            .withExplicitNamespace(enableNs).build();
        return Database.countQueryWithBinds(
            'SELECT COUNT() FROM Solo__c WHERE Only__c = :val SET OPTIONS :opts',
            new Map<String, Object>{'val' => 'pkg', 'opts' => opts},
            AccessLevel.SYSTEM_MODE);
    }
}
