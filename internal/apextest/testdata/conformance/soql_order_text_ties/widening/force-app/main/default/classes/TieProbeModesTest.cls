@IsTest private class TieProbeModesTest {
    @IsTest static void userModeClause() {
        Set<Id> ids = TieProbeKit.accounts(TieProbeKit.names(12));
        TieProbeKit.check('userModeClause', 'asc=Q#12|Q#4|q#7|r#1|r#9|R#6|s#3|S#8|s#11|Ss#10|Ss#2|sS#5 desc=Ss#10|Ss#2|sS#5|S#8|s#3|s#11|r#9|R#6|r#1|Q#12|Q#4|q#7', 'asc=' + TieProbeKit.join([SELECT Id FROM Account WHERE Id IN :ids WITH USER_MODE ORDER BY Name])
            + ' desc=' + TieProbeKit.join([SELECT Id FROM Account WHERE Id IN :ids WITH USER_MODE ORDER BY Name DESC]));
    }
    @IsTest static void accessLevelUser() {
        Set<Id> ids = TieProbeKit.accounts(TieProbeKit.names(12));
        String b = 'SELECT Id FROM Account WHERE Id IN :ids ORDER BY Name';
        TieProbeKit.check('accessLevelUser', 'asc=Q#12|Q#4|q#7|r#1|r#9|R#6|s#3|S#8|s#11|Ss#10|Ss#2|sS#5 desc=Ss#10|Ss#2|sS#5|S#8|s#3|s#11|r#9|R#6|r#1|Q#12|Q#4|q#7', 'asc=' + TieProbeKit.join(Database.query(b, AccessLevel.USER_MODE))
            + ' desc=' + TieProbeKit.join(Database.query(b + ' DESC', AccessLevel.USER_MODE)));
    }
    @IsTest static void queryWithBinds() {
        Set<Id> made = TieProbeKit.accounts(TieProbeKit.names(12));
        Map<String, Object> binds = new Map<String, Object>{'pick' => made};
        String b = 'SELECT Id FROM Account WHERE Id IN :pick ORDER BY Name';
        TieProbeKit.check('queryWithBinds', 'asc=Q#12|Q#4|q#7|r#1|r#9|R#6|s#3|S#8|s#11|Ss#10|Ss#2|sS#5 desc=Ss#10|Ss#2|sS#5|S#8|s#3|s#11|r#9|R#6|r#1|Q#12|Q#4|q#7', 'asc=' + TieProbeKit.join(Database.queryWithBinds(b, binds, AccessLevel.SYSTEM_MODE))
            + ' desc=' + TieProbeKit.join(Database.queryWithBinds(b + ' DESC', binds, AccessLevel.SYSTEM_MODE)));
    }
}
