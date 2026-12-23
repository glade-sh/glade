@IsTest private class TieProbeEnforcedTest {
    @IsTest static void securityEnforced() {
        Set<Id> ids = TieProbeKit.accounts(TieProbeKit.names(12));
        TieProbeKit.check('securityEnforced', 'asc=Q#12|Q#4|q#7|r#1|r#9|R#6|s#3|S#8|s#11|Ss#10|Ss#2|sS#5 desc=Ss#10|Ss#2|sS#5|S#8|s#3|s#11|r#9|R#6|r#1|Q#12|Q#4|q#7', 'asc=' + TieProbeKit.run('SELECT Id FROM Account WHERE Id IN :ids WITH SECURITY_ENFORCED ORDER BY Name', ids)
            + ' desc=' + TieProbeKit.run('SELECT Id FROM Account WHERE Id IN :ids WITH SECURITY_ENFORCED ORDER BY Name DESC', ids));
    }
}
