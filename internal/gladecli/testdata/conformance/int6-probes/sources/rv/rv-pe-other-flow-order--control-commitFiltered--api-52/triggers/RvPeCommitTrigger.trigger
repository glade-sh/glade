trigger RvPeCommitTrigger on RvPeCommit__e (after insert) {
    for (RvPeCommit__e signal : Trigger.new) {
        if (signal.Route__c == 'observe') {
            RvPeAlternateTestSupport.triggerLog('aftercommit');
        }
    }
}
