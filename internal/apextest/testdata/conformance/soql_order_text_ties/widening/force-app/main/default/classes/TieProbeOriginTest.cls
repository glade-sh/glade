@IsTest private class TieProbeOriginTest {
    @IsTest static void futureOrigin() {
        Set<Id> ids = TieProbeKit.accounts(TieProbeKit.names(12));
        Test.startTest();
        TieProbeAsync.viaFuture(ids);
        Test.stopTest();
        TieProbeKit.check('futureOrigin', 'asc=Q#12|Q#4|q#7|r#1|r#9|R#6|s#3|S#8|s#11|Ss#10|Ss#2|sS#5 desc=Ss#10|Ss#2|sS#5|S#8|s#3|s#11|r#9|R#6|r#1|Q#12|Q#4|q#7', TieProbeKit.readLog('future'));
    }
    @IsTest static void queueableOrigin() {
        Set<Id> ids = TieProbeKit.accounts(TieProbeKit.names(12));
        Test.startTest();
        System.enqueueJob(new TieProbeQueue(ids));
        Test.stopTest();
        TieProbeKit.check('queueableOrigin', 'asc=Q#12|Q#4|q#7|r#1|r#9|R#6|s#3|S#8|s#11|Ss#10|Ss#2|sS#5 desc=Ss#10|Ss#2|sS#5|S#8|s#3|s#11|r#9|R#6|r#1|Q#12|Q#4|q#7', TieProbeKit.readLog('queue'));
    }
    @IsTest static void batchLocatorOrigin() {
        Set<Id> ids = TieProbeKit.accounts(TieProbeKit.names(12));
        Test.startTest();
        Database.executeBatch(new TieProbeBatch(ids), 200);
        Test.stopTest();
        TieProbeKit.check('batchLocatorOrigin', 'asc=Q#12|Q#4|q#7|r#1|r#9|R#6|s#3|S#8|s#11|Ss#10|Ss#2|sS#5', TieProbeKit.readLog('batch'));
    }
}
