trigger RvPeImmediateTrigger on RvPeImmediate__e (after insert) {
    for (RvPeImmediate__e signal : Trigger.new) {
        if (signal.Route__c == 'observe') {
            RvPeAlternateTestSupport.triggerLog('immediate');
        }
    }
}
