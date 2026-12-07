global class QueryProbe67 {
    // Package-resident PLAIN query methods only: zero Database.QueryOptions
    // references and zero SET OPTIONS clauses, so this class compiles at
    // saved API 67 regardless of the SET OPTIONS surface (wave-3 isolation
    // split of the former single QueryProbe.cls). Subscriber baselines and
    // the unset case call these; a saved-67 compile failure of the options
    // class cannot erase these results.
    global static Integer countCollisionUnset() {
        return Database.countQueryWithBinds(
            'SELECT COUNT() FROM Collision__c WHERE Collide__c = :val',
            new Map<String, Object>{'val' => 'pkg'},
            AccessLevel.SYSTEM_MODE);
    }

    global static Integer countCollisionQualified() {
        return Database.countQueryWithBinds(
            'SELECT COUNT() FROM Collision__c WHERE ns__Collide__c = :val',
            new Map<String, Object>{'val' => 'pkg'},
            AccessLevel.SYSTEM_MODE);
    }

    global static Integer countSoloUnset() {
        return Database.countQueryWithBinds(
            'SELECT COUNT() FROM Solo__c WHERE Only__c = :val',
            new Map<String, Object>{'val' => 'pkg'},
            AccessLevel.SYSTEM_MODE);
    }
}
